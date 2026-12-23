package aws

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"
	"github.com/aws/smithy-go"

	"github.com/cloudssh-cli/cloudssh/internal/provider"
)

// SSM Session Manager as a provider.Relay: ssh runs
// `aws ssm start-session --document-name AWS-StartSSHSession` as its
// ProxyCommand, so an instance needs neither a reachable address nor an open
// port 22, only a registered, online SSM agent. The AWS CLI and the Session
// Manager plugin must be installed locally; cloudssh itself only checks that
// the instance is managed (ssm:DescribeInstanceInformation).

// lookPath finds local tools; tests replace it.
var lookPath = exec.LookPath

// ssmTools are the local programs the ProxyCommand needs, with where to get them.
var ssmTools = []struct{ bin, hint string }{
	{"aws", "install the AWS CLI v2"},
	{"session-manager-plugin", "install the Session Manager plugin (docs.aws.amazon.com/systems-manager/latest/userguide/session-manager-working-with-install-plugin.html)"},
}

var _ provider.Relay = (*Provider)(nil)

func (*Provider) RelayLabel() string { return "SSM Session Manager" }

// RelayCheck reports why h cannot be reached through Session Manager, or nil.
func (p *Provider) RelayCheck(ctx context.Context, h provider.Host) error {
	if h.ID == "" {
		return errors.New("instance id unknown")
	}
	if p.demo == nil { // the demo needs no local tools: it never runs the command
		for _, t := range ssmTools {
			if _, err := lookPath(t.bin); err != nil {
				return fmt.Errorf("%s not found: %s", t.bin, t.hint)
			}
		}
	}
	cl, err := p.clients()
	if err != nil {
		return err
	}
	out, err := cl.ssm.DescribeInstanceInformation(ctx, &ssm.DescribeInstanceInformationInput{
		Filters: []ssmtypes.InstanceInformationStringFilter{{Key: awssdk.String("InstanceIds"), Values: []string{h.ID}}},
	})
	if err != nil {
		return explainSSMError(err)
	}
	return managedState(h.ID, out.InstanceInformationList)
}

// managedState explains an instance's SSM registration (nil when online).
func managedState(id string, list []ssmtypes.InstanceInformation) error {
	for _, info := range list {
		if awssdk.ToString(info.InstanceId) != id {
			continue
		}
		if info.PingStatus == ssmtypes.PingStatusOnline {
			return nil
		}
		return fmt.Errorf("the SSM agent on %s is %s (stopped instance, or the agent cannot reach SSM)", id, strings.ToLower(splitCamel(string(info.PingStatus))))
	}
	return fmt.Errorf("%s is not managed by SSM: it needs the SSM agent and an instance role allowing Session Manager (AmazonSSMManagedInstanceCore)", id)
}

func explainSSMError(err error) error {
	var ae smithy.APIError
	if errors.As(err, &ae) && strings.Contains(ae.ErrorCode(), "AccessDenied") {
		return errors.New("not allowed to call ssm:DescribeInstanceInformation (see docs/iam.md)")
	}
	return fmt.Errorf("describe instance information: %w", err)
}

// splitCamel turns "ConnectionLost" into "Connection Lost".
func splitCamel(s string) string {
	var b strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// RelayCommand is the ProxyCommand that opens an SSH session to port on h
// with the same profile and region the app uses.
func (p *Provider) RelayCommand(h provider.Host, port int) []string {
	argv := []string{"aws", "ssm", "start-session", "--target", h.ID,
		"--document-name", "AWS-StartSSHSession", "--parameters", "portNumber=" + strconv.Itoa(port)}
	if r := p.Region(); r != "" {
		argv = append(argv, "--region", r)
	}
	if pr := p.Profile(); pr != "" {
		argv = append(argv, "--profile", pr)
	}
	return argv
}
