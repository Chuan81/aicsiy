package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"aicsiy/internal/app"
	"aicsiy/internal/platform"
)

func TestRecentBatchIdleOrderAndSnapshot(t *testing.T) {
	dir := t.TempDir()
	store := filepath.Join(dir, "recent.json")
	paths := make([]string, 12)
	for i := range paths {
		paths[i] = filepath.Join(dir, fmt.Sprintf("book%d.cbz", i))
		if err := os.WriteFile(paths[i], nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	synctest.Test(t, func(t *testing.T) {
		a := &AppUI{State: &app.State{}, recentStorePath: store, asyncOffloadForce: true}
		a.recordRecentAsync(paths[0])
		time.Sleep(150 * time.Millisecond)
		for _, path := range paths[1:] {
			a.recordRecentAsync(path)
		}
		a.recordRecentAsync(paths[5] + "|page.jpg")
		time.Sleep(150 * time.Millisecond)
		synctest.Wait()
		if _, err := os.Stat(store); !os.IsNotExist(err) {
			t.Fatalf("history written before idle, stat error = %v", err)
		}
		preview := a.recentSnapshot()
		if len(preview) != platform.MaxRecentItems || preview[0].Path != paths[5] || preview[1].Path != paths[11] {
			t.Fatalf("pending preview = %+v", preview)
		}
		if err := os.Remove(paths[11]); err != nil {
			t.Fatal(err)
		}
		time.Sleep(recentIdle)
		synctest.Wait()
		got := platform.LoadRecentAt(store)
		if len(got) != platform.MaxRecentItems || !slices.Equal(a.recentSnapshot(), got) {
			t.Fatalf("persisted = %+v, snapshot = %+v", got, a.recentSnapshot())
		}
		for i, index := range []int{5, 10, 9, 8, 7, 6, 4, 3, 2, 1} {
			if got[i].Path != paths[index] {
				t.Fatalf("item %d = %q, want %q", i, got[i].Path, paths[index])
			}
		}

		a.recordRecentAsync(paths[0])
		a.clearRecentHistory(nil)
		if len(a.recentSnapshot()) != 0 {
			t.Fatal("clear left pending or saved paths in the snapshot")
		}
		a.recordRecentAsync(paths[1])
		time.Sleep(2 * recentIdle)
		synctest.Wait()
		got = platform.LoadRecentAt(store)
		if len(got) != 1 || got[0].Path != paths[1] || !slices.Equal(a.recentSnapshot(), got) {
			t.Fatalf("a delayed operation crossed the clear, history = %+v", got)
		}
	})
}

func TestRecentBatchFailedClearAndExit(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Join(dir, "history")
	store := filepath.Join(parent, "recent.json")
	// A regular file in place of the directory makes the clear fail on all hosts.
	if err := os.WriteFile(parent, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		a := &AppUI{State: &app.State{}, recentStorePath: store, asyncOffloadForce: true}
		a.recordRecentAsync(dir)
		a.clearRecentHistory(nil)
		synctest.Wait()
		if !a.recentBatch.clear || len(a.recentSnapshot()) != 0 {
			t.Fatal("failed clear must stay pending with an empty snapshot")
		}
		for i := range 3 * recentBatchLimit {
			a.recordRecentAsync(filepath.Join(dir, fmt.Sprintf("gone%d.png", i)))
		}
		if n := len(a.recentBatch.pending); n > recentBatchLimit {
			t.Fatalf("pending batch grew to %d entries", n)
		}
		if err := os.Remove(parent); err != nil {
			t.Fatal(err)
		}
		if _, err := platform.RecordRecentAt(store, dir); err != nil {
			t.Fatal(err)
		}
		a.recordRecentAsync(parent)
		a.FlushRecent()
		got := platform.LoadRecentAt(store)
		if len(got) != 1 || got[0].Path != parent || !got[0].IsDir || !slices.Equal(a.recentSnapshot(), got) {
			t.Fatalf("history after clear and exit = %+v, snapshot = %+v", got, a.recentSnapshot())
		}
	})
}

func TestRecentHeadlessOpenAndClearAreSynchronous(t *testing.T) {
	dir := t.TempDir()
	store := filepath.Join(dir, "recent.json")
	a := &AppUI{State: &app.State{}, recentStorePath: store}
	a.recordRecentAsync(dir)
	if got := platform.LoadRecentAt(store); len(got) != 1 || !got[0].IsDir || !slices.Equal(a.recentSnapshot(), got) {
		t.Fatalf("directory open = %+v", got)
	}
	a.clearRecentHistory(nil)
	if len(a.recentSnapshot()) != 0 || len(platform.LoadRecentAt(store)) != 0 {
		t.Fatal("headless clear left recent entries")
	}
}
