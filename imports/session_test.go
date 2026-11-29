// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package imports

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestSessionDiscovery(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOMODCACHE", t.TempDir())
	for file, src := range map[string]string{
		"go.mod":                  "module example.com/session\ngo 1.25\n",
		"sessionwidget/widget.go": "package sessionwidget\nconst N = 1\n",
	} {
		path := filepath.Join(dir, file)
		err := os.MkdirAll(filepath.Dir(path), 0755)
		if err != nil {
			t.Fatal(err)
		}
		err = os.WriteFile(path, []byte(src), 0644)
		if err != nil {
			t.Fatal(err)
		}
	}
	session := NewSession("example.com/session")
	var envQueries atomic.Int32
	session.env.Logf = func(format string, args ...any) {
		message := fmt.Sprintf(format, args...)
		if strings.HasPrefix(message, "starting ") && strings.Contains(message, " env -json ") {
			envQueries.Add(1)
		}
	}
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
	queries := envQueries.Load()
	if queries != 1 {
		t.Errorf("started %d go env -json commands for one session, want 1", queries)
	}
}
