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

package ansible

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// hostsProject makes an empty directory current and, when content is non-empty,
// writes it as hosts.ini. Both readers here resolve that name relative to the
// working directory.
func hostsProject(t *testing.T, content string) {
	t.Helper()

	t.Chdir(t.TempDir())

	if content != "" {
		if err := os.WriteFile("hosts.ini", []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEnsureHostsIni_CreatesAUsableDefault(t *testing.T) {
	hostsProject(t, "")

	if err := EnsureHostsIni(); err != nil {
		t.Fatalf("EnsureHostsIni() error = %v, want nil", err)
	}

	// The generated file must be readable by GetInventory, since the two are
	// used together: start writes placeholder addresses, then overwrites them.
	for group, want := range map[string]int{GroupLinux: 2, GroupWindows: 1} {
		inventory, err := GetInventory(group)
		if err != nil {
			t.Fatalf("GetInventory(%q) on the generated file: %v", group, err)
		}

		if len(inventory) != want {
			t.Fatalf("%s = %+v, want %d placeholder host(s)", group, inventory, want)
		}

		for _, i := range inventory {
			if i.Address != "0.0.0.0" {
				t.Errorf("host %q address = %q, want the 0.0.0.0 placeholder", i.Name, i.Address)
			}

			// Ansible warns on every run when a host and a group share a name.
			if i.Name == group {
				t.Errorf("host %q has the same name as its group", i.Name)
			}
		}
	}
}

// TestEnsureHostsIni_LeavesAnExistingFileAlone matters because the file holds
// addresses discovered from running VMs; regenerating it would discard them.
func TestEnsureHostsIni_LeavesAnExistingFileAlone(t *testing.T) {
	const existing = "[vagrant]\ndebian ansible_host=192.168.1.10\n"

	hostsProject(t, existing)

	if err := EnsureHostsIni(); err != nil {
		t.Fatalf("EnsureHostsIni() error = %v, want nil", err)
	}

	data, err := os.ReadFile("hosts.ini")
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != existing {
		t.Errorf("hosts.ini = %q, want it untouched", string(data))
	}
}

func TestGetInventory_ReturnsOnlyTheGroupsHosts(t *testing.T) {
	hostsProject(t, `[linux]
debian ansible_host=192.0.2.10
alma   ansible_host=192.0.2.11

[windows]
win2025 ansible_host=192.0.2.12

[vagrant:children]
linux
windows

[all:vars]
ansible_user=vagrant
`)

	tests := map[string][]Inventory{
		GroupLinux:   {{Name: "debian", Address: "192.0.2.10"}, {Name: "alma", Address: "192.0.2.11"}},
		GroupWindows: {{Name: "win2025", Address: "192.0.2.12"}},
	}

	for group, want := range tests {
		got, err := GetInventory(group)
		if err != nil {
			t.Fatalf("GetInventory(%q) error = %v, want nil", group, err)
		}

		if !slices.Equal(got, want) {
			t.Errorf("GetInventory(%q) = %+v, want %+v", group, got, want)
		}
	}
}

// A hosts.ini from before the groups existed must say how to replace it.
func TestGetInventory_ExplainsAnOldFile(t *testing.T) {
	hostsProject(t, "[vagrant]\ndebian ansible_host=192.0.2.10\n")

	_, err := GetInventory(GroupLinux)
	if err == nil {
		t.Fatal("GetInventory() error = nil, want an error")
	}

	for _, want := range []string{"'linux'", "delete the file", "ansible-dev start"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to contain %q", err, want)
		}
	}
}

func TestGetInventory_ErrorsWhenTheFileIsMissing(t *testing.T) {
	hostsProject(t, "")

	if _, err := GetInventory(GroupLinux); err == nil {
		t.Error("GetInventory() error = nil, want an error when hosts.ini is absent")
	}
}
