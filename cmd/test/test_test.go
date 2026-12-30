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

package test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dcjulian29/ansible-dev/internal/ansible"
	"github.com/dcjulian29/ansible-dev/internal/target"
)

// run is not named execute: that would collide with the go-toolbox execute
// package test.go imports.
func run(args ...string) (string, error) {
	cmd := NewCommand()

	var out strings.Builder

	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)

	err := cmd.Execute()

	return out.String(), err
}

// A bare "test" prints the help, and flags without a role name are an error;
// neither reaches PreRunE. With a role name the command carries on to
// PreRunE, which stops it here: cmd/test has no ansible.cfg.
func TestNewCommand_Args(t *testing.T) {
	out, err := run()
	if err != nil || !strings.Contains(out, "Usage:") {
		t.Errorf("bare: error = %v, output = %q; want the help and no error", err, out)
	}

	want := "expects a role name"
	if _, err := run("--limit", "debian"); err == nil || err.Error() != want {
		t.Errorf("flags only: error = %v, want %q", err, want)
	}

	want = "not an Ansible development directory"
	if _, err := run("acme.nginx"); err == nil || err.Error() != want {
		t.Errorf("role given: error = %v, want %q", err, want)
	}
}

// testsWith creates a tests folder holding files, and returns it.
func testsWith(t *testing.T, files ...string) string {
	t.Helper()

	tests := t.TempDir()

	for _, f := range files {
		if err := os.WriteFile(filepath.Join(tests, f), []byte("#!/bin/sh\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return tests
}

// The scripts are kept in the development folder, not the role, so they
// never reach the published role repository.
func TestTestsFolder(t *testing.T) {
	if got, want := testsFolder("acme.nginx"), filepath.Join("tests", "acme.nginx"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Every script runs on its own operating system, in name order; other files,
// such as notes, are left alone.
func TestTestScripts_All(t *testing.T) {
	tests := testsWith(t, "b.sh", "a.sh", "c.ps1", "README.md")

	got, err := testScripts(tests, "")
	if err != nil {
		t.Fatal(err)
	}

	want := map[string][]string{
		ansible.GroupLinux:   {filepath.Join(tests, "a.sh"), filepath.Join(tests, "b.sh")},
		ansible.GroupWindows: {filepath.Join(tests, "c.ps1")},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// --script picks one script, with or without its suffix. Without it, both
// operating systems run their own script of that name.
func TestTestScripts_One(t *testing.T) {
	tests := testsWith(t, "a.sh", "b.ps1", "mounts.sh", "mounts.ps1")
	linux := []string{filepath.Join(tests, "mounts.sh")}
	windows := []string{filepath.Join(tests, "mounts.ps1")}

	for name, want := range map[string]map[string][]string{
		"mounts":     {ansible.GroupLinux: linux, ansible.GroupWindows: windows},
		"mounts.sh":  {ansible.GroupLinux: linux},
		"mounts.ps1": {ansible.GroupWindows: windows},
	} {
		got, err := testScripts(tests, name)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q, error = %v; want %q", name, got, err, want)
		}
	}
}

// A missing script, a path outside the tests folder, and a role with no
// scripts at all are errors rather than a run that tests nothing.
func TestTestScripts_Errors(t *testing.T) {
	tests := testsWith(t, "a.sh")

	for _, name := range []string{"missing", "../a.sh", filepath.Join("sub", "a.sh")} {
		if _, err := testScripts(tests, name); err == nil {
			t.Errorf("%q: no error, want one", name)
		}
	}

	empty := testsWith(t, "README.md")
	if _, err := testScripts(empty, ""); err == nil || !strings.Contains(err.Error(), "no test scripts") {
		t.Errorf("no scripts: error = %v, want 'no test scripts'", err)
	}

	if _, err := testScripts(filepath.Join(t.TempDir(), "acme.nginx"), ""); err == nil {
		t.Error("no tests folder: no error, want one")
	}
}

// The script is pushed and run with forward slashes in its path, as root on
// Linux only: Windows has no sudo. --limit is passed only when given.
func TestScriptArgs(t *testing.T) {
	linux := target.Group{Name: ansible.GroupLinux, Machines: []string{"debian", "alma"}}
	windows := target.Group{Name: ansible.GroupWindows, Machines: []string{"win2025"}}

	got := strings.Join(scriptArgs(linux, filepath.Join("tests", "acme.nginx", "a.sh"), "debian"), " ")
	if want := "-i hosts.ini debian,alma --become -m script -a tests/acme.nginx/a.sh --limit debian"; got != want {
		t.Errorf("Linux with a limit: got %q, want %q", got, want)
	}

	got = strings.Join(scriptArgs(windows, filepath.Join("tests", "acme.nginx", "a.ps1"), ""), " ")
	if want := "-i hosts.ini win2025 -m script -a tests/acme.nginx/a.ps1"; got != want {
		t.Errorf("Windows, no limit: got %q, want %q", got, want)
	}
}
