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

// Package shell implements the "ansible-dev shell" command, which
// executes an ad-hoc shell command on all hosts in the Vagrant
// development environment using the Ansible "shell" module.
package shell

import (
	"errors"
	"fmt"
	"strings"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/ansible-dev/internal/cmdargs"
	"github.com/dcjulian29/ansible-dev/internal/target"
	"github.com/dcjulian29/ansible-dev/internal/vagrant"
	"github.com/dcjulian29/go-toolbox/execute"
	"github.com/spf13/cobra"
)

// NewCommand creates and returns the Cobra command for "ansible-dev shell",
// which runs an ad-hoc shell command on the running VMs (see
// [target.Running]), or only on those of one operating system with --windows
// or --linux.
//
// Usage:
//
//	ansible-dev shell [flags] -- <command>
//
// Everything after the "--" separator is treated as the shell command to
// execute. Multiple words are joined into a single string and passed to
// the Ansible "shell" module, or "win_shell" on Windows, via its -a argument
// (see [shellArgs]). For example:
//
//	ansible-dev shell -- uptime
//	ansible-dev shell --windows -- Get-Service sshd
//
// The arguments are checked by [cmdargs.AtLeastOne]: typed bare (or with
// nothing after "--"), the command prints its help and exits 0.
//
// A PreRunE hook performs two checks before execution:
//  1. [ansible.EnsureAnsibleDirectory] — verifies the current directory
//     is a valid Ansible project. Returns a simplified "not an Ansible
//     development directory" message on failure.
//  2. [vagrant.EnsureVagrantfile] — confirms a Vagrantfile is present,
//     since the command targets Vagrant-managed hosts.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "shell [flags] -- <command>",
		Short: "Execute shell command in the Ansible development vagrant environment",
		// Checked in Args so a bare "shell" (or "shell --") prints its help
		// even outside a development folder, where PreRunE would fail first.
		// The Args function used to accept anything and stash the joined
		// words in a package variable for RunE; RunE now joins them itself.
		Args: cmdargs.AtLeastOne("a shell command after --"),
		RunE: func(cmd *cobra.Command, args []string) error {
			groups, err := target.Running(cmd)
			if err != nil {
				return err
			}

			// A command that fails on one group still runs on the other, as it
			// does for the hosts within a group.
			var failed error

			for _, group := range groups {
				failed = errors.Join(failed, execute.ExternalProgram("ansible", shellArgs(group, args)...))
			}

			return failed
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

// shellArgs returns the ansible arguments that run the words of a command on
// a group's VMs: in sh on Linux, in PowerShell on Windows.
func shellArgs(group target.Group, words []string) []string {
	module := "shell"
	if group.Name == ansible.GroupWindows {
		module = "ansible.windows.win_shell"
	}

	return []string{
		"-i", "hosts.ini",
		"-m", module,
		"-a", fmt.Sprintf("\"%s\"", strings.Join(words, " ")),
		group.Pattern(),
	}
}
