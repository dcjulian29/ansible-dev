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

package ping

import (
	"strings"
	"testing"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/ansible-dev/internal/target"
)

func TestPingArgs(t *testing.T) {
	tests := map[string]target.Group{
		"-i hosts.ini -m ping debian,alma": {
			Name: ansible.GroupLinux, Machines: []string{"debian", "alma"},
		},
		"-i hosts.ini -m ansible.windows.win_ping win2025": {
			Name: ansible.GroupWindows, Machines: []string{"win2025"},
		},
	}

	for want, group := range tests {
		if got := strings.Join(pingArgs(group), " "); got != want {
			t.Errorf("pingArgs(%s) = %q, want %q", group.Name, got, want)
		}
	}
}
