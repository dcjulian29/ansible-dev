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
	"fmt"
	"strings"

	"gopkg.in/ini.v1"
)

// The hosts.ini groups that hold the development VMs, by operating system.
// Both are children of the [vagrant] group.
const (
	GroupLinux   = "linux"
	GroupWindows = "windows"
)

// GetInventory reads the "hosts.ini" file in the current directory, parses
// the INI section of the given group ([GroupLinux] or [GroupWindows]), and
// returns a slice of Inventory entries—one per host defined in that section.
//
// An error is returned if the file cannot be loaded or the group is missing.
// A hosts.ini from before the groups existed lists every host under
// [vagrant], so the error says how to replace the file.
func GetInventory(group string) ([]Inventory, error) {
	// Ansible lists a group's children as bare names, which ini rejects
	// unless boolean keys are allowed.
	inv, err := ini.LoadSources(ini.LoadOptions{AllowBooleanKeys: true}, "hosts.ini")
	if err != nil {
		return []Inventory{}, err
	}

	section, err := inv.GetSection(group)
	if err != nil {
		return []Inventory{}, fmt.Errorf(
			"can't find the '%s' group in hosts.ini; delete the file and run 'ansible-dev start' to recreate it",
			group)
	}

	inventory := []Inventory{}

	for _, vm := range section.KeyStrings() {
		i := Inventory{
			Name:    strings.Split(vm, " ")[0],
			Address: section.Key(vm).String(),
		}

		inventory = append(inventory, i)
	}

	return inventory, nil
}
