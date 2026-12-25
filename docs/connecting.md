# Connecting to instances

SSH is the real `ssh` binary: cloudssh suspends its UI, hands your terminal to `ssh`, and resumes when you exit, so `~/.ssh/config`, agents and ProxyJump all work.

By default it uses your own keys. The SSH dialog (`S`) also offers the choices below.

## EC2 Instance Connect

No key pair needed: in the SSH dialog move to *Method* with `tab` and press `→` (or make it the default with `ssh_method: instance-connect` in the config file, or `--ssh-method instance-connect`; the older value `temporary-key` still works). cloudssh generates a throwaway ed25519 key with `ssh-keygen`, pushes the public half to the instance with `SendSSHPublicKey` (valid for about 60 seconds), runs your system `ssh` with only that key, and deletes it when the session ends. No AWS CLI is needed.

Requirements: the IAM permission `ec2-instance-connect:SendSSHPublicKey`, an AMI with Instance Connect installed (Amazon Linux 2/2023, Ubuntu 20.04+), port 22 reachable from your machine, and the right user (the dialog pre-fills the AMI's default). Private-only instances need a network path (VPN, bastion); EC2 Instance Connect Endpoint tunnels are not supported yet.

## SSM Session Manager

Needs cloudssh 0.3.0 or later (`cloudssh --version`). Until 0.3.0 is stable, use a [release candidate](install.md#release-candidates).

Instances with no reachable address or no open port 22 can still be reached when they run the SSM agent. The SSH dialog offers a **Route: SSM Session Manager** choice (`tab` to *Route*, `←/→` to pick it): cloudssh then runs your system `ssh` with

```sh
ssh -o ProxyCommand='aws ssm start-session --target i-0abc123 --document-name AWS-StartSSHSession --parameters portNumber=22 --region <region> --profile <profile>' ec2-user@i-0abc123
```

using the region and profile the app is signed in with. It is still ssh, so it combines with your key, the pem file or the *EC2 Instance Connect* method, and the host key is stored under the instance id. For an instance with no address at all, it is the only route and is preselected.

Before the dialog opens cloudssh checks the route (`ssm:DescribeInstanceInformation`): when the AWS CLI v2 or the [Session Manager plugin](https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager-working-with-install-plugin.html) is missing, the instance is not managed or its agent is offline, the choice shows as *unavailable* and selecting it says why. Requirements: the instance has the SSM agent and an instance role with `AmazonSSMManagedInstanceCore`, sshd listens on the instance, and you have the permissions in [docs/iam.md](iam.md#ssm-session-manager-optional).

## Private instances: use your own tunnel

cloudssh does not manage tunnels. If you already run one for an instance behind an [EC2 Instance Connect Endpoint](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/connect-using-eice.html), for example

```sh
aws ec2-instance-connect open-tunnel --instance-id i-0abc123 --local-port 2222
```

the SSH dialog notices it (it looks for `open-tunnel --local-port` processes that lead to the selected instance's SSH port) and offers a **Route: Running tunnel** choice (`tab` to it, `→` to switch). It is never chosen automatically, and the option does not appear when no matching tunnel runs. It combines with the Method choice (temporary key). The host key is stored under the instance id, so `known_hosts` stays valid whichever local port you pick.

Detection reads your local process list, so run the cloudssh binary directly (not `make run`, where the container cannot see your tunnel or `127.0.0.1`). Not available on Windows.
