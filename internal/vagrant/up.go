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
	"net"
	"strings"
	"time"

	"github.com/dcjulian29/go-toolbox/execute"
	"github.com/dcjulian29/go-toolbox/textformat"
)

// Up starts a named Vagrant VM, discovers its SSH address via
// "vagrant ssh-config", updates hosts.ini with the discovered IP address,
// and waits for the VM's SSH port to accept connections from the host.
//
// The port is tried up to 20 times (see [waitForPort]), with a progress dot
// for each failed attempt. If the VM answers within the limit, a green
// "[Found]" status is printed; otherwise a red "[NotFound]" status is
// printed and an error is returned.
//
// name is the Vagrant machine name as defined in the Vagrantfile and the
// [vagrant] section of hosts.ini.
//
// An error is returned if "vagrant up" fails, the IP cannot be
// discovered via ssh-config, hosts.ini cannot be updated, or the VM
// does not accept SSH connections within the retry limit.
func Up(name string) error {
	fmt.Printf(textformat.Yellow("\nBringing '%s' online...\n\n"), name)

	if err := execute.ExternalProgram("vagrant", "up", name); err != nil {
		return err
	}

	addr, port, err := getSSHAddress(name)
	if err != nil {
		return err
	}

	if err := updateHostsIni(name, addr); err != nil {
		return fmt.Errorf("failed to update hosts.ini for %s: %w", name, err)
	}

	address := net.JoinHostPort(addr, port)

	fmt.Printf(textformat.Yellow("\nSearching for '%s' at %s..."), name, address)

	if !waitForPort(address, 20, time.Second) {
		fmt.Println(textformat.Red(" [NotFound]"))
		return fmt.Errorf("can't reach SSH on the '%s' VM at %s", name, address)
	}

	fmt.Println(textformat.Green(" [Found]"))

	return nil
}

func getSSHAddress(name string) (host, port string, err error) {
	out, err := execute.ExternalProgramCapture("vagrant", "ssh-config", name)
	if err != nil {
		return "", "", fmt.Errorf("vagrant ssh-config %s: %w", name, err)
	}

	host, port = parseSSHConfig(out)
	if host == "" {
		return "", "", fmt.Errorf("HostName not found in ssh-config output for '%s'", name)
	}

	return host, port, nil
}

// parseSSHConfig returns the HostName and Port from "vagrant ssh-config"
// output. The port is 22 unless the output names another, as VirtualBox's
// forwarded port does; host is empty when there is no HostName.
func parseSSHConfig(out string) (host, port string) {
	port = "22"

	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}

		switch fields[0] {
		case "HostName":
			host = fields[1]
		case "Port":
			port = fields[1]
		}
	}

	return host, port
}

func updateHostsIni(name, addr string) error {
	return UpdateInventoryAddress("hosts.ini", name, addr)
}
