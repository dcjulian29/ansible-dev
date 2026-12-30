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

// Package stop implements the "ansible-dev stop" (aliased as "down")
// command, which gracefully shuts down all Vagrant virtual machines in
// the Ansible development environment.
package stop

import (
	"errors"
	"fmt"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/ansible-dev/internal/target"
	"github.com/dcjulian29/ansible-dev/internal/vagrant"
	"github.com/dcjulian29/go-toolbox/textformat"
	"github.com/spf13/cobra"
)

// NewCommand creates and returns the Cobra command for "ansible-dev stop",
// which gracefully halts every running VM, Linux and Windows, by delegating
// to [vagrant.Down]. The command is also aliased as "down" for convenience.
//
// It complements the "ansible-dev start" / "up" command: "start" boots and
// optionally provisions the VMs, while "stop" / "down" shuts them down
// without destroying their state. To fully tear down the environment
// (including removing VM disk images), use "ansible-dev destroy" instead.
//
// Flags:
//   - --windows: stop only the Windows VMs.
//   - --linux:   stop only the Linux VMs.
//
// A PreRunE hook performs two checks before execution:
//  1. [ansible.EnsureAnsibleDirectory] — verifies the current directory
//     is a valid Ansible project. Returns a simplified "not an Ansible
//     development directory" message on failure.
//  2. [vagrant.EnsureVagrantfile] — confirms a Vagrantfile is present
//     so that Vagrant knows which VMs to halt.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "stop",
		Aliases: []string{"down"},
		Short:   "Stops the Ansible development vagrant environment",
		RunE: func(cmd *cobra.Command, _ []string) error {
			groups, err := target.RunningIfAny(cmd)
			if err != nil {
				return err
			}

			if len(groups) == 0 {
				fmt.Println(textformat.Info("nothing to stop, no matching VM is running"))
			}

			for _, group := range groups {
				if err := vagrant.Down(group.Machines); err != nil {
					return err
				}
			}

			return nil
		},
		PreRunE: func(_ *cobra.Command, _ []string) error {
			if err := ansible.EnsureAnsibleDirectory(); err != nil {
				return errors.New("not an Ansible development directory")
			}

			return vagrant.EnsureVagrantfile()
		},
	}

	target.AddFlags(cmd)

	return cmd
}
