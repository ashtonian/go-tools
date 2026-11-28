// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package imports_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/imports"
)

func TestProcessSelfContainedFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	const src = "package p\nimport (\"fmt\"; \"io\")\nfunc F(){fmt.Println()}\n"
	got, err := imports.Process(filepath.Join(dir, "p.go"), []byte(src), nil)
	if err != nil {
		t.Fatal(err)
	}
	const want = "package p\n\nimport (\n\t\"fmt\"\n)\n\nfunc F() { fmt.Println() }\n"
	if string(got) != want {
		t.Errorf("Process returned %q, want %q", got, want)
	}
}
