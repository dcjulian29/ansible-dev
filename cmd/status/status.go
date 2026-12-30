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

// Package status implements the "ansible-dev status" command, which
// displays the current state of the Vagrant virtual machines in the
// Ansible development environment.
package status

import (
	"errors"
	"io"
	"os"
	"strings"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/ansible-dev/internal/vagrant"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

// NewCommand creates and returns the Cobra command for "ansible-dev status",
// which prints a table with the name and current state (e.g. running, off,
// not created) of every VM in the Vagrantfile, read by [vagrant.Machines].
//
// The command has no flags or positional arguments: it always shows every
// VM, since the other commands act on whichever ones are up.
//
// A PreRunE hook performs two checks before execution:
//  1. [ansible.EnsureAnsibleDirectory] — verifies the current directory
//     is a valid Ansible project. Returns a simplified "not an Ansible
//     development directory" message on failure.
//  2. [vagrant.EnsureVagrantfile] — confirms a Vagrantfile is present
//     so that "vagrant status" has a valid configuration to report on.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Output status of the Ansible development vagrant environment",
		RunE: func(_ *cobra.Command, _ []string) error {
			machines, err := vagrant.Machines()
			if err != nil {
				return err
			}

			return printMachines(os.Stdout, machines)
		},
		PreRunE: func(_ *cobra.Command, _ []string) error {
			if err := ansible.EnsureAnsibleDirectory(); err != nil {
				return errors.New("not an Ansible development directory")
			}

			return vagrant.EnsureVagrantfile()
		},
	}

	return cmd
}

// printMachines writes a table of the VMs and their states to w. Vagrant's
// state names use underscores ("not_created"), which are shown as spaces.
func printMachines(w io.Writer, machines []vagrant.Machine) error {
	table := tablewriter.NewWriter(w)
	table.Header([]string{"NAME", "STATE"})

	for _, m := range machines {
		if err := table.Append([]string{m.Name, strings.ReplaceAll(m.State, "_", " ")}); err != nil {
			return err
		}
	}

	return table.Render()
}
