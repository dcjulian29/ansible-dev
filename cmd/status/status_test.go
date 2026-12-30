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

package status

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dcjulian29/ansible-dev/internal/vagrant"
)

func TestPrintMachines(t *testing.T) {
	var out bytes.Buffer

	err := printMachines(&out, []vagrant.Machine{
		{Name: "debian", State: "running"},
		{Name: "win2025", State: "not_created"},
	})
	if err != nil {
		t.Fatalf("printMachines() error = %v", err)
	}

	for _, want := range []string{"NAME", "STATE", "debian", "running", "win2025", "not created"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output is missing %q:\n%s", want, out.String())
		}
	}
}
