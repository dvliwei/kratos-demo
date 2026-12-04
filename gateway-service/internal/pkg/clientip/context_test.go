package clientip

import (
	"context"
	"net/http/httptest"
	"testing"
)

func TestContextPreservesParentValues(t *testing.T) {
	type parentKey struct{}
	parent := context.WithValue(context.Background(), parentKey{}, "identity")
	ctx := NewContext(parent, "198.51.100.10")
	if ctx.Value(parentKey{}) != "identity" || FromContext(ctx) != "198.51.100.10" {
		t.Fatal("client IP replaced the parent context")
	}
}

func TestGetClientIPUsesConnectionAddress(t *testing.T) {
	for _, tt := range []struct {
		name, remote, want string
	}{
		{"IPv4", "198.51.100.10:1234", "198.51.100.10"},
		{"IPv6", "[2001:db8::1]:1234", "2001:db8::1"},
		{"mapped IPv4", "[::ffff:198.51.100.10]:1234", "198.51.100.10"},
		{"bare address", "198.51.100.10", "198.51.100.10"},
		{"invalid address", "not-an-ip", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/v1/game_pay/1/orders", nil)
			r.RemoteAddr = tt.remote
			r.Header.Set("X-Real-IP", "203.0.113.99")
			r.Header.Set("X-Forwarded-For", "203.0.113.99, 203.0.113.100")
			if got := GetClientIP(r); got != tt.want {
				t.Fatalf("IP = %q, want %q", got, tt.want)
			}
		})
	}
}
