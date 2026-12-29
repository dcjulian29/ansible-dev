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

// Package play implements the "ansible-dev play" command, which provisions
// a single Ansible role against the Vagrant development environment by
// generating a temporary playbook and executing it via ansible-playbook.
package play

import (
	"errors"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/ansible-dev/internal/cmdargs"
	"github.com/dcjulian29/ansible-dev/internal/target"
	"github.com/dcjulian29/ansible-dev/internal/vagrant"
	"github.com/spf13/cobra"
)

func playFromFlags(cmd *cobra.Command, role string) ansible.Play {
	flags := cmd.Flags()
	play := ansible.Play{Name: role}

	play.Tags, _ = flags.GetStringSlice("tags")
	play.AskBecomePass, _ = flags.GetBool("ask-become-password")
	play.AskVaultPass, _ = flags.GetBool("ask-vault-password")
	play.Check, _ = flags.GetBool("check")
	play.FlushCache, _ = flags.GetBool("flush-cache")
	play.Step, _ = flags.GetBool("step")
	play.Verbose, _ = flags.GetBool("verbose")

	return play
}

// NewCommand creates and returns the Cobra command for "ansible-dev play".
//
// Usage:
//
//	ansible-dev play <role> [flags]
//
// The command requires exactly one positional argument — the name of the
// Ansible role to apply — checked by [cmdargs.Required]: typed bare, it
// prints its help and exits 0; given flags but no role name, it fails with
// "expects a role name". It generates a temporary single-role playbook via
// [ansible.GenerateRolePlay] and then executes it via [ansible.ExecutePlay]
// on the running VMs (see [target.Running]), or only on those of one
// operating system with --windows or --linux.
//
// Flags are mapped to [ansible.Play] fields as follows:
//   - --tags:                 comma-separated list of Ansible tags to
//     selectively run tasks (maps to [ansible.Play.Tags]).
//   - --ask-vault-password:   prompt for the Ansible Vault password
//     (maps to [ansible.Play.AskVaultPass]).
//   - --ask-become-password:  prompt for the privilege escalation password
//     (maps to [ansible.Play.AskBecomePass]).
//   - --check, -C:            run without making changes, reporting what
//     would change (maps to [ansible.Play.Check]).
//   - --flush-cache:          clear the Ansible fact cache before the run
//     (maps to [ansible.Play.FlushCache]).
//   - --step, -s:             confirm each task before running
//     (maps to [ansible.Play.Step]).
//   - --verbose, -v:          enable verbose ansible-playbook output
//     (maps to [ansible.Play.Verbose]).
//
// A PreRunE hook validates the environment with two checks:
//  1. [ansible.EnsureAnsibleDirectory] confirms ansible.cfg is present.
//     A custom error message ("not an Ansible development directory") is
//     returned on failure.
//  2. [vagrant.EnsureVagrantfile] confirms a Vagrantfile is present.
//
// An error is returned if either pre-flight check fails, the temporary
// playbook cannot be generated, or ansible-playbook exits with a non-zero
// status.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use: "play <role>",
		// cmdargs.Required rather than cobra.ExactArgs(1): a bare "play"
		// prints the help instead of cobra's generic "accepts 1 arg(s)", even
		// outside a development folder, and "play --check" names the missing
		// role.
		Args:  cmdargs.Required("a role name"),
		Short: "Provision ansible role to Ansible development vagrant environment",
		RunE: func(cmd *cobra.Command, args []string) error {
			play := playFromFlags(cmd, args[0])

			groups, err := target.Running(cmd)
			if err != nil {
				return err
			}

			play.Limit = target.Pattern(groups)

			if err := ansible.GenerateRolePlay(play.Name); err != nil {
				return err
			}

			return ansible.ExecutePlay(play)
		},
		PreRunE: func(_ *cobra.Command, _ []string) error {
			if err := ansible.EnsureAnsibleDirectory(); err != nil {
				return errors.New("not an Ansible development directory")
			}

			return vagrant.EnsureVagrantfile()
		},
	}

	cmd.Flags().BoolP("verbose", "v", false, "tell Ansible to print more debug messages")
	cmd.Flags().Bool("ask-vault-password", false, "ask for vault password")
	cmd.Flags().Bool("ask-become-password", false, "ask for privilege escalation password")
	cmd.Flags().BoolP("check", "C", false, "don't make any changes; report what would change")
	cmd.Flags().Bool("flush-cache", false, "clear the fact cache for every host in inventory")
	cmd.Flags().BoolP("step", "s", false, "one-step-at-a-time: confirm each task before running")
	cmd.Flags().StringSlice("tags", []string{}, "only plays and task tagged with these values")

	target.AddFlags(cmd)

	return cmd
}
