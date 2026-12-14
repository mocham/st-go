package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveHookSeesAtomicSaveAndFailureBlocksQuit(t *testing.T) {
	file := filepath.Join(t.TempDir(), "note with spaces.txt")
	if err := os.WriteFile(file, []byte("before\n"), 0600); err != nil {
		t.Fatal(err)
	}
	e := newEditor(defaultJournalOptions())
	b, err := e.open(file, false)
	if err != nil {
		t.Fatal(err)
	}
	defer e.close(true)
	calls := 0
	e.afterSave = func(path string) error {
		calls++
		data, err := os.ReadFile(path)
		if err != nil || string(data) != "before!\n" {
			t.Fatalf("hook before save: %q %v", data, err)
		}
		return errors.New("mirror unavailable")
	}
	editKeys(e, "A!<Esc>:wq<Enter>")
	if e.quit || calls != 1 || b.dirty() || !strings.Contains(e.message, "save hook failed") {
		t.Fatalf("hook failure: quit=%v calls=%d dirty=%v message=%q", e.quit, calls, b.dirty(), e.message)
	}
	e.afterSave = func(path string) error { return runSaveHook(`test -f "$GOVIM_SAVED_PATH"`, path) }
	if err := e.saveBuffer(b, false, false); err != nil {
		t.Fatal(err)
	}
	if err := runSaveHook("exit 3", file); err == nil {
		t.Fatal("hook failure ignored")
	}
}
