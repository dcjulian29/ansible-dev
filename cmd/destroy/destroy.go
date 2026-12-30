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

// Package destroy implements the "ansible-dev destroy" command, which tears
// down the Vagrant-based virtual machine environment and removes all local
// development artifacts.
package destroy

import (
	"errors"
	"fmt"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/ansible-dev/internal/target"
	"github.com/dcjulian29/ansible-dev/internal/vagrant"
	"github.com/dcjulian29/go-toolbox/textformat"
	"github.com/spf13/cobra"
)

// NewCommand creates and returns the Cobra command for "ansible-dev destroy".
//
// The command delegates to [vagrant.Destroy], which force-destroys every VM
// that exists, running or not, and removes the ansible.log and .tmp artifacts
// from the current directory. The .vagrant directory goes too once no VM is
// left.
//
// Flags:
//   - --windows: destroy only the Windows VMs.
//   - --linux:   destroy only the Linux VMs.
//
// A PreRunE hook performs three checks before execution:
//  1. Calls [ansible.EnsureAnsibleDirectory] to confirm the current
//     directory contains an ansible.cfg file.
//  2. Calls [ansible.EnsureHostsIni] to recreate hosts.ini if it is
//     missing, since it says which group each VM belongs to.
//  3. Calls [vagrant.EnsureVagrantfile] to confirm a Vagrantfile is
//     present.
//
// An error is returned if either pre-flight check fails or if the
// destroy operation itself encounters a failure.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "destroy",
		Short: "Destroy the Ansible development vagrant environment",
		RunE: func(cmd *cobra.Command, _ []string) error {
			names, others, err := target.Existing(cmd)
			if err != nil {
				return err
			}

			if len(names) == 0 {
				fmt.Println(textformat.Info("no matching VM exists, only removing local files"))
			}

			return vagrant.Destroy(names, others)
		},
		PreRunE: func(_ *cobra.Command, _ []string) error {
			if err := ansible.EnsureAnsibleDirectory(); err != nil {
				return errors.New("not an Ansible development directory")
			}

			if err := ansible.EnsureHostsIni(); err != nil {
				return err
			}

			return vagrant.EnsureVagrantfile()
		},
	}

	target.AddFlags(cmd)

	return cmd
}
