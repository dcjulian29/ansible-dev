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

package target

import (
	"reflect"
	"strings"
	"testing"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/ansible-dev/internal/vagrant"
	"github.com/spf13/cobra"
)

// machines returns debian, alma and win2025 in the given states.
func machines(debian, alma, windows string) []vagrant.Machine {
	return []vagrant.Machine{
		{Name: "debian", State: debian},
		{Name: "alma", State: alma},
		{Name: "win2025", State: windows},
	}
}

func inventory() []Group {
	return []Group{
		{Name: ansible.GroupLinux, Machines: []string{"debian", "alma"}},
		{Name: ansible.GroupWindows, Machines: []string{"win2025"}},
	}
}

func TestChoose(t *testing.T) {
	tests := map[string]struct {
		only     string
		machines []vagrant.Machine
		keep     func(vagrant.Machine) bool
		want     []Group
	}{
		"both groups up": {
			machines: machines("running", "running", "running"),
			keep:     vagrant.Machine.Running,
			want:     inventory(),
		},
		"narrowed to Windows": {
			only:     ansible.GroupWindows,
			machines: machines("running", "running", "running"),
			keep:     vagrant.Machine.Running,
			want:     inventory()[1:],
		},
		"a stopped VM is left out of its group": {
			machines: machines("running", "off", "not_created"),
			keep:     vagrant.Machine.Running,
			want:     []Group{{Name: ansible.GroupLinux, Machines: []string{"debian"}}},
		},
		"a stopped VM still exists": {
			machines: machines("not_created", "off", "running"),
			keep:     vagrant.Machine.Exists,
			want: []Group{
				{Name: ansible.GroupLinux, Machines: []string{"alma"}},
				{Name: ansible.GroupWindows, Machines: []string{"win2025"}},
			},
		},
		"the chosen group is down": {
			only:     ansible.GroupLinux,
			machines: machines("off", "off", "running"),
			keep:     vagrant.Machine.Running,
			want:     []Group{},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := choose(tt.only, inventory(), tt.machines, tt.keep)
			if err != nil {
				t.Fatalf("choose() error = %v, want nil", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("choose() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestChoose_ErrorsOnAVMMissingFromTheInventory(t *testing.T) {
	stray := vagrant.Machine{Name: "stray", State: "running"}

	if _, err := choose("", inventory(), []vagrant.Machine{stray}, vagrant.Machine.Running); err == nil ||
		!strings.Contains(err.Error(), "'stray'") {
		t.Errorf("choose() error = %v, want it to name the VM", err)
	}

	// One that is defined but not up is no reason to stop.
	stray.State = "not_created"

	if _, err := choose("", inventory(), []vagrant.Machine{stray}, vagrant.Machine.Running); err != nil {
		t.Errorf("choose() error = %v, want nil for a VM that is not up", err)
	}
}

// others decides whether destroy deletes .vagrant, which would orphan any VM
// that still exists.
func TestSplit(t *testing.T) {
	tests := map[string]struct {
		only   string
		groups []Group
		names  string
		others bool
	}{
		"every VM":                       {"", inventory(), "debian alma win2025", false},
		"Windows, Linux still exists":    {ansible.GroupWindows, inventory(), "win2025", true},
		"Windows, the only one left":     {ansible.GroupWindows, inventory()[1:], "win2025", false},
		"Windows, only Linux exists":     {ansible.GroupWindows, inventory()[:1], "", true},
		"no VM exists in either group":   {"", nil, "", false},
		"Linux, and no VM exists at all": {ansible.GroupLinux, nil, "", false},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			names, others := split(tt.only, tt.groups)

			if got := strings.Join(names, " "); got != tt.names || others != tt.others {
				t.Errorf("split() = %q, %v; want %q, %v", got, others, tt.names, tt.others)
			}
		})
	}
}

func TestPattern(t *testing.T) {
	if got := inventory()[0].Pattern(); got != "debian,alma" {
		t.Errorf("Pattern() = %q, want %q", got, "debian,alma")
	}

	if got := Pattern(inventory()); got != "debian,alma,win2025" {
		t.Errorf("Pattern(both groups) = %q, want %q", got, "debian,alma,win2025")
	}
}

func TestAddFlags(t *testing.T) {
	run := func(args ...string) (string, error) {
		only := ""

		cmd := &cobra.Command{
			Use:           "ping",
			SilenceErrors: true,
			SilenceUsage:  true,
			RunE: func(cmd *cobra.Command, _ []string) error {
				only = onlyGroup(cmd)
				return nil
			},
		}

		AddFlags(cmd)
		cmd.SetArgs(args)

		err := cmd.Execute()

		return only, err
	}

	for flag, want := range map[string]string{
		"--windows": ansible.GroupWindows,
		"--linux":   ansible.GroupLinux,
	} {
		if got, err := run(flag); err != nil || got != want {
			t.Errorf("%s chose %q, error = %v; want %q", flag, got, err, want)
		}
	}

	if got, err := run(); err != nil || got != "" {
		t.Errorf("no flag chose %q, error = %v; want no group", got, err)
	}

	if _, err := run("--windows", "--linux"); err == nil {
		t.Error("both flags together: error = nil, want an error")
	}
}
