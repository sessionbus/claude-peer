// SPDX-License-Identifier: MIT

package claude

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestModelsUseServiceWorkingDirectoryForNativePath(t *testing.T) {
	script := `#!/bin/sh
IFS= read -r request || exit 1
printf '%s\n' '{"type":"control_response","response":{"request_id":"1","subtype":"success","response":{"models":[{"value":"fixture-model"}]}}}'
`
	t.Run("current directory", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)
		t.Setenv("PATH", ".")
		models, err := (&Wrapper{}).Models(t.Context())
		if err != nil || !slices.Equal(models, []string{"fixture-model"}) {
			t.Fatalf("models = %v, error = %v", models, err)
		}
	})
	t.Run("parent entry with logical cwd", func(t *testing.T) {
		root := t.TempDir()
		work := filepath.Join(root, "real", "work")
		bin := filepath.Join(root, "real", "bin")
		for _, path := range []string{work, bin} {
			if err := os.MkdirAll(path, 0700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(root, "logical")
		if err := os.Symlink(work, link); err != nil {
			t.Fatal(err)
		}
		t.Chdir(link)
		t.Setenv("PWD", link)
		t.Setenv("PATH", "../bin")
		models, err := (&Wrapper{}).Models(t.Context())
		if err != nil || !slices.Equal(models, []string{"fixture-model"}) {
			t.Fatalf("models = %v, error = %v", models, err)
		}
	})
}
