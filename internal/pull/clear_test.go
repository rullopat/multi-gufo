package pull

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// writeCache makes a disk cache as Gufo leaves one, bytes large; with none
// it holds only the lock file.
func writeCache(t *testing.T, dataDir, name string, bytes int) string {
	t.Helper()
	dir := filepath.Join(dataDir, name, "cache")
	if err := os.MkdirAll(filepath.Join(dir, "v2", "manifests"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, cacheLock), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if bytes > 0 {
		if err := os.WriteFile(filepath.Join(dir, "v2", "manifests", "state"), make([]byte, bytes), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func cacheNames(caches []Cache) string {
	var names []string
	for _, c := range caches {
		names = append(names, c.Name)
	}
	return strings.Join(names, ",")
}

func TestPlanClear_NamedAndUnused(t *testing.T) {
	st, store, _ := keepStack(t)
	data := st.Gufo.DataDir
	chat := writeCache(t, data, "chat", 3000)
	writeCache(t, data, "chat-long", 0)     // a cache folder with nothing in it
	writeCache(t, data, "not-pulled", 2000) // in the stack, its model not installed
	writeCache(t, data, "old-name", 1000)   // no model of the stack
	writeCache(t, data, "transcribe", 500)  // installed and not named: stays
	stranger := filepath.Join(data, "stranger", "cache")
	if err := os.MkdirAll(stranger, 0o755); err != nil { // no lock file: not Gufo's
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stranger, "notes"), make([]byte, 900), 0o644); err != nil {
		t.Fatal(err)
	}
	// A cache folder that is a link to another one isn't followed.
	if err := os.MkdirAll(filepath.Join(data, "linked"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(chat, filepath.Join(data, "linked", "cache")); err != nil {
		t.Fatal(err)
	}

	plan, err := PlanClear(st, []string{"chat", "chat-long", "speech"}, false, store)
	if err != nil {
		t.Fatalf("PlanClear: %v", err)
	}
	if cacheNames(plan.Clear) != "chat" || strings.Join(plan.None, ",") != "chat-long,speech" || len(plan.Busy) != 0 {
		t.Errorf("named: clear %s, none %v, busy %v", cacheNames(plan.Clear), plan.None, plan.Busy)
	}
	if c := plan.Clear[0]; c.Dir != chat || c.Bytes != 3000 || c.Why != "" || plan.Bytes() != 3000 {
		t.Errorf("chat = %+v", c)
	}

	plan, err = PlanClear(st, []string{"chat"}, true, store)
	if err != nil {
		t.Fatalf("PlanClear -unused: %v", err)
	}
	if cacheNames(plan.Clear) != "chat,not-pulled,old-name" {
		t.Errorf("with -unused: clear %s", cacheNames(plan.Clear))
	}
	if plan.Clear[1].Why != "not installed" || plan.Clear[2].Why != "not in the stack" {
		t.Errorf("why = %q, %q", plan.Clear[1].Why, plan.Clear[2].Why)
	}
	var out bytes.Buffer
	plan.Describe(&out)
	for _, want := range []string{
		"Prompt caches to delete, about 0.0 GB:",
		filepath.Join(data, "old-name", "cache") + "  (not in the stack)",
		filepath.Join(data, "not-pulled", "cache") + "  (not installed)",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the plan lacks %q:\n%s", want, out.String())
		}
	}

	if _, err := PlanClear(st, []string{"nobody"}, false, store); err == nil {
		t.Error("a name that isn't in the stack should fail")
	}
}

func TestPlanClear_LeavesACacheAServerHolds(t *testing.T) {
	st, store, _ := keepStack(t)
	chat := writeCache(t, st.Gufo.DataDir, "chat", 3000)
	writeCache(t, st.Gufo.DataDir, "speech", 700)

	// As a Gufo server does: an exclusive flock on the lock file.
	server, err := os.OpenFile(filepath.Join(chat, cacheLock), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	if err := syscall.Flock(int(server.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}

	plan, err := PlanClear(st, []string{"chat", "speech"}, false, store)
	if err != nil {
		t.Fatalf("PlanClear: %v", err)
	}
	if cacheNames(plan.Busy) != "chat" || cacheNames(plan.Clear) != "speech" {
		t.Fatalf("busy %s, clear %s", cacheNames(plan.Busy), cacheNames(plan.Clear))
	}
	var out bytes.Buffer
	plan.Describe(&out)
	if !strings.Contains(out.String(), "In use by a running server, left alone: chat (0.0 GB). Unload the model first.") {
		t.Errorf("plan:\n%s", out.String())
	}

	// A server that took the cache after the plan was made keeps it.
	plan.Clear = append(plan.Clear, plan.Busy...)
	out.Reset()
	err = RunClear(plan, &out)
	if err == nil || !strings.Contains(err.Error(), "1 of 2 weren't deleted: chat") {
		t.Errorf("err = %v\n%s", err, out.String())
	}
	if dirSize(chat) != 3000 {
		t.Errorf("the held cache lost its files: %d bytes left", dirSize(chat))
	}
}

func TestRunClear_EmptiesTheCacheAndKeepsItsLock(t *testing.T) {
	st, store, _ := keepStack(t)
	data := st.Gufo.DataDir
	chat := writeCache(t, data, "chat", 3000)
	other := writeCache(t, data, "transcribe", 500)
	for _, f := range []string{filepath.Join(data, "chat", "measure.log"), filepath.Join(data, "chat", "xdg-cache", "kernel")} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("kept"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	plan, err := PlanClear(st, []string{"chat"}, false, store)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := RunClear(plan, &out); err != nil {
		t.Fatalf("RunClear: %v\n%s", err, out.String())
	}
	entries, err := os.ReadDir(chat)
	if err != nil || len(entries) != 1 || entries[0].Name() != cacheLock {
		t.Errorf("the cache should hold only its lock file: %v, %v", entries, err)
	}
	if dirSize(other) != 500 || dirSize(filepath.Join(data, "chat")) != 8 {
		t.Errorf("another cache has %d bytes, and the model's other files %d", dirSize(other), dirSize(filepath.Join(data, "chat")))
	}
	// The lock is free again, and a second run finds nothing to delete.
	unlock, err := lockCache(chat)
	if err != nil {
		t.Fatalf("the lock wasn't given back: %v", err)
	}
	unlock()
	plan, _ = PlanClear(st, []string{"chat"}, false, store)
	out.Reset()
	plan.Describe(&out)
	if len(plan.Clear) != 0 || !strings.Contains(out.String(), "Nothing cached on disk for: chat.") || !strings.Contains(out.String(), "No prompt cache to delete.") {
		t.Errorf("second plan: %+v\n%s", plan, out.String())
	}
}

func TestPlanKeep_SaysWhichCachesStay(t *testing.T) {
	st, store, _ := keepStack(t)
	writeCache(t, st.Gufo.DataDir, "speech", 4000)
	writeCache(t, st.Gufo.DataDir, "chat", 9000) // kept: not counted
	plan, err := PlanKeep(st, []string{"chat"}, store)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	plan.Describe(&out)
	if plan.Caches != 4000 || !strings.Contains(out.String(), "Their prompt caches on disk stay, 0.0 GB: multi-gufo clear -unused deletes them afterwards.") {
		t.Errorf("caches = %d\n%s", plan.Caches, out.String())
	}
}
