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

package initialize

import (
	"os"
	"regexp"
	"slices"
	"testing"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/go-toolbox/filesystem"
)

// The Vagrantfile and hosts.ini come from separate templates. A VM named in
// only one of them could not be started, or would be refused by every command
// that follows the VMs.
func TestInitialize_VMsMatchTheInventory(t *testing.T) {
	t.Chdir(t.TempDir())

	cmd := NewCommand()
	cmd.SetArgs([]string{})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	data, err := os.ReadFile("Vagrantfile")
	if err != nil {
		t.Fatal(err)
	}

	defined := []string{}
	for _, m := range regexp.MustCompile(`config\.vm\.define "([^"]+)"`).FindAllStringSubmatch(string(data), -1) {
		defined = append(defined, m[1])
	}

	listed := []string{}

	for _, group := range []string{ansible.GroupLinux, ansible.GroupWindows} {
		hosts, err := ansible.GetInventory(group)
		if err != nil {
			t.Fatal(err)
		}

		for _, host := range hosts {
			listed = append(listed, host.Name)

			if !filesystem.FileExist("host_vars/" + host.Name + ".yml") {
				t.Errorf("host_vars/%s.yml was not created", host.Name)
			}
		}
	}

	if !slices.Equal(defined, listed) {
		t.Errorf("Vagrantfile defines %q, hosts.ini lists %q; want the same VMs", defined, listed)
	}
}
