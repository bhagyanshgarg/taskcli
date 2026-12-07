package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bhagyanshgarg/taskcli/task"
)

func TestLoadMissingFileIsEmptyList(t *testing.T) {
	l, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(l.Tasks) != 0 || l.NextID != 0 {
		t.Errorf("list = %+v, want empty", l)
	}
}

func TestSaveThenLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	var l task.List
	l.Add("write tests")
	l.Add("ship it")
	l.Complete(1)

	if err := Save(path, l); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.NextID != 2 || len(got.Tasks) != 2 {
		t.Fatalf("got %+v", got)
	}
	if got.Tasks[0].Title != "write tests" || !got.Tasks[0].Done || got.Tasks[1].Done {
		t.Errorf("tasks changed in round trip: %+v", got.Tasks)
	}
}

func TestLoadCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	os.WriteFile(path, []byte("{not json"), 0o644)
	if _, err := Load(path); err == nil {
		t.Error("expected parse error")
	}
}

func TestLoadUnreadablePath(t *testing.T) {
	if _, err := Load(t.TempDir()); err == nil { // a directory, not a file
		t.Error("expected read error")
	}
}

func TestSaveBadPath(t *testing.T) {
	if err := Save(filepath.Join(t.TempDir(), "no", "dir", "f.json"), task.List{}); err == nil {
		t.Error("expected write error")
	}
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("HOME", "/home/x")
	got, err := DefaultPath()
	if err != nil || got != "/home/x/.taskcli.json" {
		t.Errorf("got %q, %v", got, err)
	}
}
