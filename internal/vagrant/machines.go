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
	"bytes"
	"fmt"
	"os/exec"
	"strings"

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

	// Not execute.ExternalProgramCapture: it drops stdout when the program
	// fails, and that is where Vagrant's message is.
	var stdout, stderr bytes.Buffer

	cmd := exec.Command("vagrant", "status", "--machine-readable")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	_ = spin.Start()

	err = cmd.Run()

	_ = spin.Stop()

	if err != nil {
		return nil, statusError(err, stdout.String(), stderr.String())
	}

	return parseMachines(stdout.String()), nil
}

// statusError adds Vagrant's own message to a failed "vagrant status
// --machine-readable". Vagrant writes it to stdout as
// "timestamp,,error-exit,class,message", with newlines and commas escaped.
// Only errors from before it reads the Vagrantfile's VMs go to stderr.
func statusError(err error, stdout, stderr string) error {
	message := strings.TrimSpace(stderr)

	for _, line := range strings.Split(stdout, "\n") {
		fields := strings.SplitN(strings.TrimSpace(line), ",", 5)
		if len(fields) == 5 && fields[2] == "error-exit" {
			message = strings.NewReplacer(`\n`, "\n", `\r`, "", "%!(VAGRANT_COMMA)", ",").Replace(fields[4])
		}
	}

	if message == "" {
		return fmt.Errorf("vagrant status: %w", err)
	}

	return fmt.Errorf("vagrant status: %w\n%s", err, message)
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
