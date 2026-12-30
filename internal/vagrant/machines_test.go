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
	"errors"
	"slices"
	"testing"
)

func TestParseMachines(t *testing.T) {
	// Shortened from real output. "action" lines also have a "state"-like
	// field, and the last line repeats every state in its text.
	const out = "1798320054,debian,action,read_state,start\r\n" +
		"1798320055,debian,action,read_state,end\r\n" +
		"1798320068,debian,provider-name,hyperv\r\n" +
		"1798320068,debian,state,running\r\n" +
		"1798320068,debian,state-human-short,running\r\n" +
		"1798320073,alma,state,off\r\n" +
		"1798320074,win2025,state,not_created\r\n" +
		"1798320074,,ui,info,Current machine states:\\n\\ndebian running (hyperv)\r\n"

	want := []Machine{{"debian", "running"}, {"alma", "off"}, {"win2025", "not_created"}}

	if got := parseMachines(out); !slices.Equal(got, want) {
		t.Errorf("parseMachines() = %v, want %v", got, want)
	}
}

func TestStatusError(t *testing.T) {
	exit := errors.New("exit status 1")

	tests := []struct {
		name, stdout, stderr, want string
	}{
		{
			// Real output, shortened, for a VM name that isn't defined.
			name: "message on stdout",
			stdout: "1798601280,,ui,error,The machine was not found.\r\n" +
				"1798601280,,error-exit,Vagrant::Errors::MachineNotFound," +
				"The machine%!(VAGRANT_COMMA) 'x'%!(VAGRANT_COMMA) was not found\\nfor this environment.\r\n",
			want: "vagrant status: exit status 1\nThe machine, 'x', was not found\nfor this environment.",
		},
		{
			name:   "message on stderr",
			stderr: "Vagrant failed to initialize at a very early stage\r\n",
			want:   "vagrant status: exit status 1\nVagrant failed to initialize at a very early stage",
		},
		{
			name: "no message",
			want: "vagrant status: exit status 1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := statusError(exit, tt.stdout, tt.stderr)

			if err.Error() != tt.want {
				t.Errorf("statusError() = %q, want %q", err, tt.want)
			}

			if !errors.Is(err, exit) {
				t.Error("statusError() does not wrap the original error")
			}
		})
	}
}

func TestMachineState(t *testing.T) {
	tests := []struct {
		state           string
		running, exists bool
	}{
		{"running", true, true},
		{"off", false, true},
		{"poweroff", false, true},
		{"not_created", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			machine := Machine{Name: "debian", State: tt.state}

			if got := machine.Running(); got != tt.running {
				t.Errorf("Running() = %v, want %v", got, tt.running)
			}

			if got := machine.Exists(); got != tt.exists {
				t.Errorf("Exists() = %v, want %v", got, tt.exists)
			}
		})
	}
}
