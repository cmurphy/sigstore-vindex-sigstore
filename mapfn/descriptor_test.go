// Copyright 2026 The Sigstore Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mapfn_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// mapFnDirs returns the names of the directories under mapfn/, each of which
// holds one MapFn and is named after its key schema.
func mapFnDirs(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	return dirs
}

// Each MapFn has a descriptor, mapper.json, which is written by hand: its key
// schema, and the version of its key rules. A release of the MapFn publishes
// the file as it is, and its tag carries the major and minor version. The
// file is the only statement of that version, so it is held to its form here.
func TestDescriptors(t *testing.T) {
	for _, name := range mapFnDirs(t) {
		raw, err := os.ReadFile(filepath.Join(name, "mapper.json"))
		if err != nil {
			t.Errorf("the %s MapFn has no descriptor: %v", name, err)
			continue
		}
		// The three fields of the descriptor, and no other. A version that is
		// negative or not a whole number does not fit its field.
		var d struct {
			KeySchema    *string `json:"keySchema"`
			MajorVersion *uint32 `json:"majorVersion"`
			MinorVersion *uint32 `json:"minorVersion"`
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&d); err != nil {
			t.Errorf("%s/mapper.json: %v", name, err)
			continue
		}
		if _, err := dec.Token(); err != io.EOF {
			t.Errorf("%s/mapper.json holds more than one JSON value", name)
		}
		if d.KeySchema == nil || d.MajorVersion == nil || d.MinorVersion == nil {
			t.Errorf("%s/mapper.json lacks keySchema, majorVersion or minorVersion", name)
			continue
		}
		if *d.KeySchema != name {
			t.Errorf("%s/mapper.json has the key schema %q, want %q", name, *d.KeySchema, name)
		}
		// The version of a MapFn's key rules starts at 1.0.
		if *d.MajorVersion < 1 {
			t.Errorf("%s/mapper.json has the major version %d, want 1 or more", name, *d.MajorVersion)
		}
	}
}

// The release workflow builds and releases the MapFns in its own list: its
// plan job has no checkout to read the directories under mapfn/ from. A MapFn
// that the list lacks would not be built, and would have no release.
func TestWorkflowListsEveryMapFn(t *testing.T) {
	workflow, err := os.ReadFile("../.github/workflows/build_container.yml")
	if err != nil {
		t.Fatal(err)
	}
	lists := regexp.MustCompile(`(?m)^\s*MAPFNS: '(.*)'$`).FindAllSubmatch(workflow, -1)
	if len(lists) != 1 {
		t.Fatalf("the workflow sets MAPFNS %d times, want once", len(lists))
	}
	var listed []string
	if err := json.Unmarshal(lists[0][1], &listed); err != nil {
		t.Fatalf("MAPFNS is %s, which is not a JSON list: %v", lists[0][1], err)
	}
	dirs := mapFnDirs(t)
	slices.Sort(listed)
	slices.Sort(dirs)
	if !slices.Equal(listed, dirs) {
		t.Errorf("the workflow lists the MapFns %v, and the directories under mapfn/ are %v", listed, dirs)
	}
}
