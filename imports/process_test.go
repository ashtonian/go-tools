// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package imports_test

import (
	"os"
	"path/filepath"
	"sync"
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

func TestSessionDiscovery(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOMODCACHE", t.TempDir())
	for file, src := range map[string]string{
		"go.mod":           "module example.com/session\ngo 1.25\n",
		"sessionwidget/widget.go": "package sessionwidget\nconst N = 1\n",
	} {
		path := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	session := imports.NewSession("example.com/session")
	const src = "package p\nfunc f(){fmt.Println(sessionwidget.N)}\n"
	const want = "package p\n\nimport (\n\t\"fmt\"\n\n\t\"example.com/session/sessionwidget\"\n)\n\nfunc f() { fmt.Println(sessionwidget.N) }\n"
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			got, err := session.Process("p.go", []byte(src), nil)
			if err != nil || string(got) != want {
				t.Errorf("Process = %q, %v, want %q", got, err, want)
			}
		})
	}
	wg.Wait()
}
