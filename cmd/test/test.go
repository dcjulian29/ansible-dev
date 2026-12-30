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

// Package test implements the "ansible-dev test" command, which runs a
// role's test scripts on the hosts of the Vagrant development environment,
// so a role change can be checked again after every "ansible-dev play".
package test

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/ansible-dev/internal/cmdargs"
	"github.com/dcjulian29/ansible-dev/internal/target"
	"github.com/dcjulian29/ansible-dev/internal/vagrant"
	"github.com/dcjulian29/go-toolbox/execute"
	"github.com/dcjulian29/go-toolbox/textformat"
	"github.com/spf13/cobra"
)

func testsFolder(role string) string {
	return filepath.Join("tests", role)
}

// testScripts returns a role's test scripts by hosts.ini group: *.sh for
// Linux, *.ps1 for Windows. A group without any is left out, since a role may
// support only one of them; finding none at all is an error.
//
// script, when not empty, picks one script. Its suffix is optional: with it,
// the script belongs to one group; without it, to each that has one.
func testScripts(testsDir, script string) (map[string][]string, error) {
	if filepath.Base(script) != script && script != "" {
		return nil, fmt.Errorf("test script '%s' must be a file name in %s", script, testsDir)
	}

	scripts := map[string][]string{}

	for group, suffix := range map[string]string{
		ansible.GroupLinux:   ".sh",
		ansible.GroupWindows: ".ps1",
	} {
		paths, err := filepath.Glob(filepath.Join(testsDir, "*"+suffix))
		if err != nil {
			return nil, err
		}

		for _, path := range paths {
			name := filepath.Base(path)
			if script == "" || name == script || name == script+suffix {
				scripts[group] = append(scripts[group], path)
			}
		}
	}

	if len(scripts) == 0 && script != "" {
		return nil, fmt.Errorf("test script '%s' not found in %s", script, testsDir)
	}

	if len(scripts) == 0 {
		return nil, fmt.Errorf("no test scripts (*.sh or *.ps1) in %s", testsDir)
	}

	return scripts, nil
}

// scriptArgs returns the ansible arguments that run a script on a group's
// VMs: as root on Linux, and on Windows as the vagrant user, who is already an
// administrator.
func scriptArgs(group target.Group, script, limit string) []string {
	args := []string{"-i", "hosts.ini", group.Pattern()}

	if group.Name == ansible.GroupLinux {
		args = append(args, "--become")
	}

	args = append(args, "-m", "script", "-a", filepath.ToSlash(script))

	if limit != "" {
		args = append(args, "--limit", limit)
	}

	return args
}

// withinLimit returns the groups that have a VM matching limit. Ansible fails
// when a limit leaves no host, so "--limit debian" would otherwise fail on the
// Windows group. Only Ansible can evaluate its patterns, so it is asked.
func withinLimit(groups []target.Group, limit string) ([]target.Group, error) {
	if limit == "" {
		return groups, nil
	}

	matching := []target.Group{}

	for _, g := range groups {
		_, err := execute.ExternalProgramCapture("ansible",
			"-i", "hosts.ini", g.Pattern(), "--limit", limit, "--list-hosts")
		if err == nil {
			matching = append(matching, g)
		}
	}

	if len(matching) == 0 {
		return nil, fmt.Errorf("no running VM matches the limit '%s'", limit)
	}

	return matching, nil
}

// NewCommand creates and returns the Cobra command for "ansible-dev test".
//
// Usage:
//
//	ansible-dev test <role> [--script <name>] [--limit <pattern>] [--windows | --linux]
//
// It runs the scripts in the development folder's tests/<role> (see
// [testsFolder]), one ansible run per script (see [scriptArgs]), on the
// running VMs (see [target.Running]) or those matching --limit: *.sh on
// Linux, *.ps1 on Windows.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "test <role>",
		Short: "Run a role's test scripts on the Ansible development vagrant environment",
		Args:  cmdargs.Required("a role name"),
		RunE: func(cmd *cobra.Command, args []string) error {
			script, _ := cmd.Flags().GetString("script")
			limit, _ := cmd.Flags().GetString("limit")

			role := ansible.InstalledRoleName(args[0])

			if _, err := ansible.RoleFolder(role); err != nil {
				return err
			}

			if !ansible.RoleFolderExists(role) {
				return fmt.Errorf("role '%s' folder not present", role)
			}

			scripts, err := testScripts(testsFolder(role), script)
			if err != nil {
				return err
			}

			groups, err := target.Running(cmd)
			if err != nil {
				return err
			}

			groups, err = withinLimit(groups, limit)
			if err != nil {
				return err
			}

			ran := false

			for _, group := range groups {
				if len(scripts[group.Name]) == 0 {
					fmt.Println(textformat.Warn(fmt.Sprintf("no matching test script for the %s VMs", group.Name)))
				}

				for _, s := range scripts[group.Name] {
					name := filepath.Base(s)
					ran = true

					fmt.Println(textformat.Info(fmt.Sprintf("running test '%s'", name)))

					if err := execute.ExternalProgram("ansible", scriptArgs(group, s, limit)...); err != nil {
						return fmt.Errorf("test '%s' failed: %w", name, err)
					}
				}
			}

			if !ran {
				return errors.New("no test was run")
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

	cmd.Flags().String("script", "", "run only this script from tests/<role> (.sh or .ps1 optional)")
	cmd.Flags().String("limit", "", "run only on hosts matching this ansible pattern")

	target.AddFlags(cmd)

	return cmd
}
