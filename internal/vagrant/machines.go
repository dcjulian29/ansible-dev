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
	"strings"

	"github.com/dcjulian29/go-toolbox/execute"
	"github.com/dcjulian29/go-toolbox/spinner"
)

// Machine is a VM defined in the Vagrantfile and the state Vagrant reports
// for it. State names other than "running" and "not_created" differ between
// providers: a stopped VM is "off" on Hyper-V and "poweroff" on VirtualBox.
type Machine struct {
	Name  string
	State string
}

// Running reports whether the VM is up.
func (m Machine) Running() bool {
	return m.State == "running"
}

// Exists reports whether the VM has been created, running or not.
func (m Machine) Exists() bool {
	return m.State != "not_created"
}

// Machines returns every VM in the Vagrantfile with its current state, in
// the order the Vagrantfile defines them.
//
// Vagrant queries the provider several times for each running VM, which
// takes about 20 seconds with two up on Hyper-V, so a spinner is shown.
//
// An error is returned if "vagrant status" fails.
func Machines() ([]Machine, error) {
	spin, err := spinner.New("Checking which VMs are up...")
	if err != nil {
		return nil, fmt.Errorf("failed to create spinner: %w", err)
	}

	_ = spin.Start()

	out, err := execute.ExternalProgramCapture("vagrant", "status", "--machine-readable")

	_ = spin.Stop()

	if err != nil {
		return nil, fmt.Errorf("vagrant status: %w", err)
	}

	return parseMachines(out), nil
}

// parseMachines reads the VM states from "vagrant status --machine-readable"
// output, whose lines are "timestamp,target,type,data". Only the "state"
// lines matter; there is one for each VM.
func parseMachines(out string) []Machine {
	machines := []Machine{}

	for _, line := range strings.Split(out, "\n") {
		fields := strings.Split(strings.TrimSpace(line), ",")
		if len(fields) != 4 || fields[2] != "state" {
			continue
		}

		machines = append(machines, Machine{Name: fields[1], State: fields[3]})
	}

	return machines
}
