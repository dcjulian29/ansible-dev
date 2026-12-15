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
	"strings"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/ansible-dev/internal/cmdargs"
	"github.com/dcjulian29/ansible-dev/internal/vagrant"
	"github.com/dcjulian29/go-toolbox/execute"
	"github.com/dcjulian29/go-toolbox/filesystem"
	"github.com/dcjulian29/go-toolbox/textformat"
	"github.com/spf13/cobra"
)

func testsFolder(role string) string {
	return filepath.Join("tests", role)
}

func testScripts(testsDir, script string) ([]string, error) {
	if script != "" {
		if filepath.Base(script) != script {
			return nil, fmt.Errorf("test script '%s' must be a file name in %s", script, testsDir)
		}

		if !strings.HasSuffix(script, ".sh") {
			script += ".sh"
		}

		path := filepath.Join(testsDir, script)
		if !filesystem.FileExist(path) {
			return nil, fmt.Errorf("test script '%s' not found in %s", script, testsDir)
		}

		return []string{path}, nil
	}

	scripts, err := filepath.Glob(filepath.Join(testsDir, "*.sh"))
	if err != nil {
		return nil, err
	}

	if len(scripts) == 0 {
		return nil, fmt.Errorf("no test scripts (*.sh) in %s", testsDir)
	}

	return scripts, nil
}

func scriptArgs(script, limit string) []string {
	args := []string{
		"-i", "hosts.ini",
		"all",
		"--become",
		"-m", "script",
		"-a", filepath.ToSlash(script),
	}

	if limit != "" {
		args = append(args, "--limit", limit)
	}

	return args
}

// NewCommand creates and returns the Cobra command for "ansible-dev test".
//
// Usage:
//
//	ansible-dev test <role> [--script <name>] [--limit <pattern>]
//
// It runs the *.sh scripts in the development folder's tests/<role> (see
// [testsFolder]), one ansible run per script (see [scriptArgs]), on every
// host in hosts.ini, or on those matching --limit.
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

			for _, s := range scripts {
				name := filepath.Base(s)

				fmt.Println(textformat.Info(fmt.Sprintf("running test '%s'", name)))

				if err := execute.ExternalProgram("ansible", scriptArgs(s, limit)...); err != nil {
					return fmt.Errorf("test '%s' failed: %w", name, err)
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

	cmd.Flags().String("script", "", "run only this script from tests/<role> (.sh optional)")
	cmd.Flags().String("limit", "", "run only on hosts matching this ansible pattern")

	return cmd
}
