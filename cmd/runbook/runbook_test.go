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

package runbook

import "testing"

// Every flag must reach the Play. --ask-become-password and --flush-cache
// used to be read under names that were never registered, so they parsed
// without error and then silently did nothing.
func TestPlayFromFlags_ReadsEveryFlag(t *testing.T) {
	cmd := NewCommand()

	err := cmd.ParseFlags([]string{"--ask-become-password", "--flush-cache", "--step", "--verbose"})
	if err != nil {
		t.Fatal(err)
	}

	got := playFromFlags(cmd)

	for name, set := range map[string]bool{
		"AskBecomePass": got.AskBecomePass,
		"FlushCache":    got.FlushCache,
		"Step":          got.Step,
		"Verbose":       got.Verbose,
	} {
		if !set {
			t.Errorf("%s = false, want true when its flag is given", name)
		}
	}
}
