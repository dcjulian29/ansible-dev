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

package vagrant

import (
	"fmt"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/go-toolbox/execute"
	"github.com/dcjulian29/go-toolbox/textformat"
)

// Down gracefully stops every Vagrant VM listed in the Linux and Windows
// groups of the local hosts.ini inventory file (see [ansible.GetInventory])
// by running "vagrant halt <name>" for each. A yellow status line is printed
// to stdout before each VM is halted.
//
// An error is returned if hosts.ini cannot be loaded, a group is missing, or
// any individual "vagrant halt" invocation fails. Execution stops at the
// first failure, leaving remaining VMs in their current state.
func Down() error {
	for _, group := range []string{ansible.GroupLinux, ansible.GroupWindows} {
		inventory, err := ansible.GetInventory(group)
		if err != nil {
			return err
		}

		for _, host := range inventory {
			fmt.Printf(textformat.Yellow("\nStopping '%s'...\n\n"), host.Name)

			if err := execute.ExternalProgram("vagrant", "halt", host.Name); err != nil {
				return err
			}
		}
	}

	return nil
}
