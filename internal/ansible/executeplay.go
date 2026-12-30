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
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/dcjulian29/go-toolbox/execute"
	"github.com/dcjulian29/go-toolbox/filesystem"
)

// playArguments turns the fields of play into ansible-playbook flags, without
// the playbook path. It is separate from ExecutePlay so a test can check every
// field without running ansible-playbook.
func playArguments(play Play) []string {
	var param []string

	if len(play.Tags) > 0 {
		param = append(param, "--tags", strings.Join(play.Tags, ","))
	}

	if play.Limit != "" {
		param = append(param, "--limit", play.Limit)
	}

	if play.FlushCache {
		param = append(param, "--flush-cache")
	}

	if play.Check {
		param = append(param, "--check")
	}

	if play.AskVaultPass {
		param = append(param, "--ask-vault-password")
	}

	if play.AskBecomePass {
		param = append(param, "--ask-become-pass")
	}

	if play.Verbose {
		param = append(param, "-v")
	}

	if play.Step {
		param = append(param, "--step")
	}

	return param
}

// ExecutePlay runs the ansible-playbook command using the temporary playbook
// located at ".tmp/play.yml". Command-line flags are derived from the fields
// of the supplied Play struct. If an "ansible.log" file exists it is removed
// before execution. An error is returned if the playbook does not exist, if
// the log cannot be removed, or if ansible-playbook exits with a non-zero
// status.
func ExecutePlay(play Play) error {
	if !filesystem.FileExist(".tmp/play.yml") {
		return errors.New("can't execute playbook: .tmp/play.yml does not exist")
	}

	param := append(playArguments(play), ".tmp/play.yml")

	if filesystem.FileExist("ansible.log") {
		err := os.Remove("ansible.log")
		if err != nil {
			return fmt.Errorf("can't remove ansible.log: %v", err)
		}
	}

	if err := execute.ExternalProgram("ansible-playbook", param...); err != nil {
		return fmt.Errorf("can't execute playbook: %v", err)
	}

	return nil
}
