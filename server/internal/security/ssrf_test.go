package security

import (
	"context"
	"net"
	"net/url"
	"testing"
)

func TestOriginValidatorAllowsPrivateCamera(t *testing.T) {
	validator, err := NewOriginValidator(nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := validator.Validate(context.Background(), "rtsp://192.168.1.10:554/stream"); err != nil {
		t.Fatalf("private camera rejected: %v", err)
	}
	if _, err := validator.Validate(context.Background(), "rtsp://10.0.0.2/live"); err != nil {
		t.Fatalf("private camera rejected: %v", err)
	}
}

func TestOriginValidatorBlocksLoopbackWithoutAllowlist(t *testing.T) {
	validator, err := NewOriginValidator(nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := validator.Validate(context.Background(), "rtsp://127.0.0.1:8554/live"); err == nil {
		t.Fatal("loopback accepted without allowlist")
	}
}

func TestOriginValidatorAllowsExplicitLoopback(t *testing.T) {
	validator, err := NewOriginValidator([]string{"127.0.0.1/32"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := validator.Validate(context.Background(), "rtsp://127.0.0.1:8554/live"); err != nil {
		t.Fatalf("explicit loopback rejected: %v", err)
	}
}

func TestOriginValidatorRejectsUnsafeURLs(t *testing.T) {
	validator, err := NewOriginValidator(nil)
	if err != nil {
		t.Fatal(err)
	}
	cases := []string{
		"http://192.168.1.10/live",
		"rtsps://192.168.1.10/live",
		"rtsp+ws://192.168.1.10/live",
		"rtsp://user:pass@192.168.1.10/live",
		"rtsp://192.168.1.10/",
		"rtsp://169.254.169.254/latest/meta-data",
	}
	for _, value := range cases {
		if _, err := validator.Validate(context.Background(), value); err == nil {
			t.Fatalf("unsafe URL accepted: %s", value)
		}
	}
}

func TestPinOriginResolvesOnceAndHonorsDeniedNetworks(t *testing.T) {
	validator, err := NewOriginValidator(nil, "198.51.100.0/24")
	if err != nil {
		t.Fatal(err)
	}
	resolved := []net.IP{net.ParseIP("192.0.2.20"), net.ParseIP("192.0.2.10")}
	validator.resolve = func(context.Context, string) ([]net.IP, error) { return resolved, nil }

	original, err := url.Parse("rtsp://camera.example:8554/live")
	if err != nil {
		t.Fatal(err)
	}
	pinned, err := validator.Pin(context.Background(), original)
	if err != nil {
		t.Fatal(err)
	}
	if pinned.Host != "192.0.2.10:8554" || original.Host != "camera.example:8554" {
		t.Fatalf("expected deterministic numeric dial destination and preserved hostname")
	}

	resolved = append(resolved, net.ParseIP("198.51.100.30"))
	if _, err := validator.Pin(context.Background(), original); err == nil {
		t.Fatal("mixed DNS response containing a denied destination was accepted")
	}
}
