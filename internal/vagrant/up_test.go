/*
Copyright © 2026 Julian Easterling

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package vagrant

import (
	"net"
	"testing"
	"time"
)

func TestParseSSHConfig(t *testing.T) {
	tests := []struct {
		name, out, host, port string
	}{
		{"direct address", "Host windows\n  HostName 192.0.2.10\n  User vagrant\n  Port 22\n", "192.0.2.10", "22"},
		{"forwarded port", "Host debian\r\n  HostName 127.0.0.1\r\n  Port 2222\r\n", "127.0.0.1", "2222"},
		{"no port", "Host debian\n  HostName 192.0.2.10\n", "192.0.2.10", "22"},
		{"no host name", "Host debian\n  Port 22\n", "", "22"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host, port := parseSSHConfig(tt.out)
			if host != tt.host || port != tt.port {
				t.Errorf("parseSSHConfig() = %q, %q, want %q, %q", host, port, tt.host, tt.port)
			}
		})
	}
}

// listen opens a TCP listener on address and closes it when the test ends.
func listen(t *testing.T, address string) net.Listener {
	t.Helper()

	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatalf("net.Listen(%q): %v", address, err)
	}

	t.Cleanup(func() { _ = listener.Close() })

	return listener
}

func TestWaitForPort_FindsAnOpenPort(t *testing.T) {
	listener := listen(t, "127.0.0.1:0")

	if !waitForPort(listener.Addr().String(), 1, time.Millisecond) {
		t.Error("waitForPort() = false for a listening port, want true")
	}
}

func TestWaitForPort_GivesUpOnAClosedPort(t *testing.T) {
	const interval = 20 * time.Millisecond

	listener := listen(t, "127.0.0.1:0")
	address := listener.Addr().String()
	_ = listener.Close()

	start := time.Now()

	if waitForPort(address, 3, interval) {
		t.Fatal("waitForPort() = true for a closed port, want false")
	}

	// Two pauses between three attempts: a refused connection must not use
	// up the attempts at once.
	if elapsed := time.Since(start); elapsed < 2*interval {
		t.Errorf("gave up after %v, want at least %v", elapsed, 2*interval)
	}
}
