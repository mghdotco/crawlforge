package netguard

import (
	"errors"
	"net/netip"
	"testing"
)

func TestValidateURLBlocksPrivateAndInvalidSchemes(t *testing.T) {
	blocked := []string{
		"http://127.0.0.1/admin",
		"http://localhost:8080/",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.1/",
		"http://192.168.1.1/",
		"http://[::1]/",
	}
	for _, raw := range blocked {
		if _, err := ValidateURL(raw, false); !errors.Is(err, ErrBlockedIP) {
			t.Fatalf("expected ErrBlockedIP for %q, got %v", raw, err)
		}
	}

	if _, err := ValidateURL("file:///etc/passwd", true); !errors.Is(err, ErrInvalidScheme) {
		t.Fatalf("expected ErrInvalidScheme for file://, got %v", err)
	}

	u, err := ValidateURL("http://127.0.0.1:9000/test#frag", true)
	if err != nil {
		t.Fatalf("expected localhost allowed when allowPrivate=true: %v", err)
	}
	if u.Fragment != "" {
		t.Fatalf("expected fragment stripped, got %q", u.Fragment)
	}
}

func TestIsDisallowedAddr(t *testing.T) {
	if !IsDisallowedAddr(netip.MustParseAddr("172.16.0.5")) {
		t.Fatal("172.16.0.5 must be blocked")
	}
	if IsDisallowedAddr(netip.MustParseAddr("93.184.216.34")) {
		t.Fatal("public IP 93.184.216.34 should be allowed")
	}
}
