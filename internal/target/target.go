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

// Package target works out which development VMs a command acts on. The
// commands follow whatever is up, so the operating system is chosen once, by
// "ansible-dev start", and --windows or --linux only narrow a command when
// both are.
package target

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/ansible-dev/internal/vagrant"
	"github.com/spf13/cobra"
)

// Group is the VMs of one operating system that a command acts on. Name is
// their hosts.ini group, [ansible.GroupLinux] or [ansible.GroupWindows].
type Group struct {
	Name     string
	Machines []string
}

// Pattern returns the VMs as an Ansible host pattern. It names each VM, not
// the group, because the group may also hold VMs that are stopped.
func (g Group) Pattern() string {
	return strings.Join(g.Machines, ",")
}

// Pattern returns the VMs of every group as one Ansible host pattern, for a
// play that runs once on all of them.
func Pattern(groups []Group) string {
	patterns := []string{}
	for _, g := range groups {
		patterns = append(patterns, g.Pattern())
	}

	return strings.Join(patterns, ",")
}

// AddFlags adds --windows and --linux to a command that follows the VMs.
func AddFlags(cmd *cobra.Command) {
	cmd.Flags().Bool(ansible.GroupWindows, false, "act only on the Windows VMs")
	cmd.Flags().Bool(ansible.GroupLinux, false, "act only on the Linux VMs")
	cmd.MarkFlagsMutuallyExclusive(ansible.GroupWindows, ansible.GroupLinux)
}

// Running returns the running VMs by group, Linux first, narrowed by the
// flags from [AddFlags]. A group with none running is left out.
//
// An error naming the command that starts them is returned if none are.
func Running(cmd *cobra.Command) ([]Group, error) {
	groups, err := RunningIfAny(cmd)
	if err != nil {
		return nil, err
	}

	if len(groups) == 0 {
		return nil, notRunning(onlyGroup(cmd))
	}

	return groups, nil
}

// RunningIfAny is [Running] for a command such as "stop", which has nothing
// left to do when no VM is running: finding none is not an error.
func RunningIfAny(cmd *cobra.Command) ([]Group, error) {
	return find(onlyGroup(cmd), vagrant.Machine.Running)
}

// Existing returns the names of the VMs that have been created, running or
// not, narrowed by the flags from [AddFlags]. Finding none is not an error.
//
// others reports whether the flags left out any VM that exists, so that
// "destroy" knows if the state Vagrant keeps for them is still needed.
func Existing(cmd *cobra.Command) (names []string, others bool, err error) {
	groups, err := find("", vagrant.Machine.Exists)
	if err != nil {
		return nil, false, err
	}

	names, others = split(onlyGroup(cmd), groups)

	return names, others, nil
}

// split returns the VMs of the group named by only, or of every group when it
// is empty, and whether that leaves out any others.
func split(only string, groups []Group) (names []string, others bool) {
	for _, g := range groups {
		if only != "" && g.Name != only {
			others = true
			continue
		}

		names = append(names, g.Machines...)
	}

	return names, others
}

func onlyGroup(cmd *cobra.Command) string {
	for _, group := range []string{ansible.GroupWindows, ansible.GroupLinux} {
		if set, _ := cmd.Flags().GetBool(group); set {
			return group
		}
	}

	return ""
}

func notRunning(only string) error {
	switch only {
	case ansible.GroupWindows:
		return errors.New("no Windows VM is running; run 'ansible-dev start --windows'")
	case ansible.GroupLinux:
		return errors.New("no Linux VM is running; run 'ansible-dev start'")
	default:
		return errors.New("no VM is running; run 'ansible-dev start'")
	}
}

func find(only string, keep func(vagrant.Machine) bool) ([]Group, error) {
	// hosts.ini is read first: it is instant, and its error should not come
	// after a long wait for Vagrant.
	groups := []Group{}

	for _, name := range []string{ansible.GroupLinux, ansible.GroupWindows} {
		inventory, err := ansible.GetInventory(name)
		if err != nil {
			return nil, err
		}

		group := Group{Name: name}
		for _, host := range inventory {
			group.Machines = append(group.Machines, host.Name)
		}

		groups = append(groups, group)
	}

	machines, err := vagrant.Machines()
	if err != nil {
		return nil, err
	}

	return choose(only, groups, machines, keep)
}

// choose reduces groups to the VMs that keep accepts, and to the group named
// by only when it is not empty.
//
// A VM that keep accepts but hosts.ini does not list is an error. Skipping it
// would let a command report success without having touched a VM that is up.
func choose(only string, groups []Group, machines []vagrant.Machine, keep func(vagrant.Machine) bool) ([]Group, error) {
	kept := []string{}

	for _, m := range machines {
		if !keep(m) {
			continue
		}

		if !slices.ContainsFunc(groups, func(g Group) bool { return slices.Contains(g.Machines, m.Name) }) {
			return nil, fmt.Errorf("the '%s' VM is not in the linux or windows group in hosts.ini", m.Name)
		}

		kept = append(kept, m.Name)
	}

	chosen := []Group{}

	for _, g := range groups {
		if only != "" && g.Name != only {
			continue
		}

		names := []string{}

		for _, name := range g.Machines {
			if slices.Contains(kept, name) {
				names = append(names, name)
			}
		}

		if len(names) > 0 {
			chosen = append(chosen, Group{Name: g.Name, Machines: names})
		}
	}

	return chosen, nil
}
