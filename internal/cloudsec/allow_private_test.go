package cloudsec

import (
	"context"
	"net/netip"
	"testing"
)

func TestAllowPrivatePermitsLabAddressesButBlocksLinkLocal(t *testing.T) {
	c := Checker{
		AllowPrivate: true,
		Lookup: func(_ context.Context, host string) ([]netip.Addr, error) {
			switch host {
			case "lab.internal", "localhost":
				return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
			case "meta.example":
				return []netip.Addr{netip.MustParseAddr("169.254.169.254")}, nil
			default:
				return []netip.Addr{netip.MustParseAddr("10.0.0.5")}, nil
			}
		},
	}

	for _, allowed := range []string{
		"http://127.0.0.1:8080/v1",
		"http://[::1]:8080/v1",
		"http://10.0.0.5:11434",
		"http://192.168.1.20:3000",
		"http://localhost:8080",
		"http://lab.internal/api",
	} {
		if res := c.Check(allowed); !res.Allowed {
			t.Errorf("Check(%q) blocked with AllowPrivate=true: %s", allowed, res.Reason)
		}
		if res, err := c.Validate(context.Background(), allowed); err != nil || !res.Allowed {
			t.Errorf("Validate(%q) blocked with AllowPrivate=true: res=%+v err=%v", allowed, res, err)
		}
	}

	for _, denied := range []string{
		"http://169.254.169.254/latest/meta-data/",
		"http://[fe80::1]/",
		"http://meta.example/",
		"file:///etc/passwd",
	} {
		if res, err := c.Validate(context.Background(), denied); err != nil || res.Allowed {
			t.Errorf("Validate(%q) should remain blocked even with AllowPrivate=true: res=%+v err=%v", denied, res, err)
		}
	}
}

func TestDefaultCheckerReadsEnv(t *testing.T) {
	t.Setenv(AllowPrivateEnv, "")
	if DefaultChecker().AllowPrivate {
		t.Fatal("AllowPrivate should be false by default")
	}
	t.Setenv(AllowPrivateEnv, "true")
	if !DefaultChecker().AllowPrivate {
		t.Fatal("AllowPrivate should be true when NEOAGENT_HTTP_ALLOW_PRIVATE=true")
	}
}
