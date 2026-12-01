package services

import (
	"net"
	"testing"
)

func TestValidateActivityPictureURL(t *testing.T) {
	rejected := []string{
		"",
		"http://example.com/a.png",
		"https://user:pass@example.com/a.png",
		"https://127.0.0.1/a.png",
		"https://10.1.2.3/a.png",
		"https://169.254.169.254/latest/meta-data",
		"https://192.168.1.1/a.png",
		"https://[::1]/a.png",
		"https://localhost/a.png",
		"https://metadata.google.internal/computeMetadata/v1/",
		"file:///etc/passwd",
	}
	for _, raw := range rejected {
		if err := validateActivityPictureURL(raw); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}

	if err := validateActivityPictureURL("https://example.com/a.png"); err != nil {
		t.Fatal(err)
	}
}

func TestIsDisallowedIP(t *testing.T) {
	blocked := []string{"127.0.0.1", "10.0.0.1", "172.16.0.1", "192.168.0.1", "169.254.169.254", "100.64.0.1", "0.0.0.1", "::1", "fd00::1", "fe80::1"}
	for _, raw := range blocked {
		if !isDisallowedIP(net.ParseIP(raw)) {
			t.Fatalf("allowed %s", raw)
		}
	}
	if isDisallowedIP(net.ParseIP("8.8.8.8")) {
		t.Fatal("blocked public address")
	}
}
