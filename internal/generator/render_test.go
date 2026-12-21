package generator

import (
	"strings"
	"testing"

	"github.com/routeforge/routeforge/internal/config"
)

func TestForceHTTPS(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		for _, secure := range []bool{false, true} {
			server := config.Server{Name: "app.test", Listen: 80, ForceHTTPS: enabled}
			if secure {
				server.TLS = &config.TLS{Certificate: "/cert.pem", Key: "/key.pem"}
			}
			output, err := Render(&config.Config{Servers: []config.Server{server}})
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(string(output), "return 308 https://$host$request_uri;"); got != (enabled && !secure) {
				t.Fatalf("force_https=%v TLS=%v: unexpected output %s", enabled, secure, output)
			}
		}
	}
}
