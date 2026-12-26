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
	"fmt"
	"net"
	"time"
)

// waitForPort tries to open a TCP connection to address ("host:port") up to
// attempts times and reports whether one succeeded. It prints a progress dot
// after each failed attempt.
//
// It checks a port rather than pinging because Windows Server's firewall
// drops ICMP echo requests by default, so a ping never finds a Windows VM
// that is up and accepting SSH.
func waitForPort(address string, attempts int, interval time.Duration) bool {
	for attempt := range attempts {
		// A refused connection returns at once, unlike a timeout. Without the
		// pause, every attempt could be spent before sshd has started.
		if attempt > 0 {
			time.Sleep(interval)
		}

		conn, err := net.DialTimeout("tcp", address, time.Second)
		if err == nil {
			_ = conn.Close()

			return true
		}

		fmt.Print(".")
	}

	return false
}
