package aws

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"
	"github.com/aws/smithy-go"

	"github.com/cloudssh-cli/cloudssh/internal/provider"
)

type fakeSSM struct {
	in  *ssm.DescribeInstanceInformationInput
	out *ssm.DescribeInstanceInformationOutput
	err error
}

func (f *fakeSSM) DescribeInstanceInformation(_ context.Context, in *ssm.DescribeInstanceInformationInput, _ ...func(*ssm.Options)) (*ssm.DescribeInstanceInformationOutput, error) {
	f.in = in
	return f.out, f.err
}

func withSSM(f *fakeSSM) *Provider {
	return &Provider{cl: &clients{ssm: f}, region: "eu-west-1", profileInUse: "prod"}
}

// allTools pretends the AWS CLI and the plugin are installed.
func allTools(t *testing.T, missing ...string) {
	t.Helper()
	old := lookPath
	t.Cleanup(func() { lookPath = old })
	lookPath = func(bin string) (string, error) {
		for _, m := range missing {
			if m == bin {
				return "", errors.New("not found")
			}
		}
		return "/usr/bin/" + bin, nil
	}
}

func info(id string, ping ssmtypes.PingStatus) *ssm.DescribeInstanceInformationOutput {
	return &ssm.DescribeInstanceInformationOutput{InstanceInformationList: []ssmtypes.InstanceInformation{{InstanceId: awssdk.String(id), PingStatus: ping}}}
}

func TestRelayCheckAsksSSMAboutTheInstance(t *testing.T) {
	allTools(t)
	f := &fakeSSM{out: info("i-1", ssmtypes.PingStatusOnline)}
	if err := withSSM(f).RelayCheck(context.Background(), provider.Host{ID: "i-1"}); err != nil {
		t.Fatal(err)
	}
	if len(f.in.Filters) != 1 || awssdk.ToString(f.in.Filters[0].Key) != "InstanceIds" || !reflect.DeepEqual(f.in.Filters[0].Values, []string{"i-1"}) {
		t.Fatalf("filter: %+v", f.in.Filters)
	}
}

func TestRelayCheckExplainsWhyNot(t *testing.T) {
	ctx := context.Background()
	h := provider.Host{ID: "i-1"}
	for _, tc := range []struct {
		name    string
		missing []string
		f       *fakeSSM
		host    provider.Host
		want    string
	}{
		{"no id", nil, &fakeSSM{}, provider.Host{}, "instance id unknown"},
		{"no cli", []string{"aws"}, &fakeSSM{}, h, "aws not found: install the AWS CLI"},
		{"no plugin", []string{"session-manager-plugin"}, &fakeSSM{}, h, "session-manager-plugin not found"},
		{"not managed", nil, &fakeSSM{out: &ssm.DescribeInstanceInformationOutput{}}, h, "i-1 is not managed by SSM"},
		{"offline", nil, &fakeSSM{out: info("i-1", ssmtypes.PingStatusConnectionLost)}, h, "agent on i-1 is connection lost"},
		{"denied", nil, &fakeSSM{err: &smithy.GenericAPIError{Code: "AccessDeniedException"}}, h, "not allowed to call ssm:DescribeInstanceInformation"},
		{"other", nil, &fakeSSM{err: errors.New("throttled")}, h, "describe instance information: throttled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			allTools(t, tc.missing...)
			err := withSSM(tc.f).RelayCheck(ctx, tc.host)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestRelayCommandStartsAnSSHSessionWithTheAppsProfileAndRegion(t *testing.T) {
	got := withSSM(&fakeSSM{}).RelayCommand(provider.Host{ID: "i-1"}, 22)
	want := []string{"aws", "ssm", "start-session", "--target", "i-1", "--document-name", "AWS-StartSSHSession",
		"--parameters", "portNumber=22", "--region", "eu-west-1", "--profile", "prod"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
	t.Setenv("AWS_PROFILE", "")
	bare := (&Provider{}).RelayCommand(provider.Host{ID: "i-1"}, 2222)
	if strings.Contains(strings.Join(bare, " "), "--profile") || strings.Contains(strings.Join(bare, " "), "--region") || bare[len(bare)-1] != "portNumber=2222" {
		t.Fatalf("no profile or region to pass: %q", bare)
	}
}

func TestDemoRelayReflectsTheAgents(t *testing.T) {
	allTools(t, "aws", "session-manager-plugin") // the demo needs neither
	p := NewDemo(1000)
	ctx := context.Background()
	byName := map[string]provider.Host{}
	page, err := (&instances{p: p}).List(ctx, provider.Query{})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range page.Rows {
		if h, ok := r.Ref.(provider.Host); ok {
			byName[h.Name] = h
		}
	}
	for name, want := range map[string]string{"web-prod-1": "", "bastion-01": "", "legacy-ftp": "not managed by SSM"} {
		h, ok := byName[name]
		if !ok {
			t.Fatalf("no demo instance %s", name)
		}
		err := p.RelayCheck(ctx, h)
		if (want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: got %v, want %q", name, err, want)
		}
	}
}

func TestDemoSSMRejectsWhatItDoesNotImplement(t *testing.T) {
	d := &demoSSM{a: buildDemoAccounts(timeNow())[0]}
	ctx := context.Background()
	if _, err := d.DescribeInstanceInformation(ctx, &ssm.DescribeInstanceInformationInput{
		Filters: []ssmtypes.InstanceInformationStringFilter{{Key: awssdk.String("PlatformTypes"), Values: []string{"Linux"}}},
	}); err == nil {
		t.Error("unknown filter keys must fail like the real API")
	}
	if _, err := d.DescribeInstanceInformation(ctx, &ssm.DescribeInstanceInformationInput{MaxResults: awssdk.Int32(100)}); err == nil {
		t.Error("MaxResults above 50 must fail")
	}
	out, err := d.DescribeInstanceInformation(ctx, &ssm.DescribeInstanceInformationInput{MaxResults: awssdk.Int32(5)})
	if err != nil || len(out.InstanceInformationList) != 5 || out.NextToken == nil {
		t.Fatalf("paging: %v %+v", err, out)
	}
}
