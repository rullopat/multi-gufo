package pull

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
)

// cacheLock is the file Gufo locks in a disk cache's folder for as long as a
// server owns it (flock, exclusive). Gufo creates it with the folder.
const cacheLock = "LOCK"

// Cache is the prompt cache a text model keeps on disk: the cache folder of
// its data directory.
type Cache struct {
	// Name is the model's, or the folder's when no model of the stack
	// has that name.
	Name string
	// Dir is the cache folder.
	Dir string
	// Bytes is the size of what it holds.
	Bytes int64
	// Why says why clear -unused takes it; empty for a cache named.
	Why string
}

// ClearPlan is what deleting prompt caches means on this machine.
type ClearPlan struct {
	// Clear are the caches to empty.
	Clear []Cache
	// Busy are caches a running server holds: clear leaves them.
	Busy []Cache
	// None are models named that have nothing cached on disk.
	None []string
}

// PlanClear finds the prompt caches on disk of the models named (model
// names, as stack.Expand gives them), and with unused those in the data
// directory that no installed model of the stack owns: a deleted model's,
// or one left under a name the stack no longer has. It deletes nothing.
func PlanClear(st *stack.Stack, names []string, unused bool, store *gufo.Store) (ClearPlan, error) {
	var plan ClearPlan
	seen := map[string]bool{}
	add := func(name, why string) error {
		if seen[name] {
			return nil
		}
		seen[name] = true
		c := Cache{Name: name, Dir: filepath.Join(st.Gufo.DataDir, name, "cache"), Why: why}
		if !isCache(c.Dir) {
			if why == "" {
				plan.None = append(plan.None, name)
			}
			return nil
		}
		if c.Bytes = dirSize(c.Dir); c.Bytes == 0 {
			if why == "" {
				plan.None = append(plan.None, name)
			}
			return nil
		}
		unlock, err := lockCache(c.Dir)
		switch {
		case errors.Is(err, errCacheBusy):
			plan.Busy = append(plan.Busy, c)
		case err != nil:
			return err
		default:
			unlock()
			plan.Clear = append(plan.Clear, c)
		}
		return nil
	}
	for _, name := range names {
		if _, ok := st.Models[name]; !ok {
			return plan, fmt.Errorf("%s is not a model of this stack", name)
		}
		if err := add(name, ""); err != nil {
			return plan, err
		}
	}
	if unused {
		entries, err := os.ReadDir(st.Gufo.DataDir)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return plan, err
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			why := "not in the stack"
			if m, ok := st.Models[e.Name()]; ok {
				if installed(m, store) {
					continue
				}
				why = "not installed"
			}
			if err := add(e.Name(), why); err != nil {
				return plan, err
			}
		}
	}
	sort.Slice(plan.Clear, func(i, j int) bool { return plan.Clear[i].Name < plan.Clear[j].Name })
	sort.Slice(plan.Busy, func(i, j int) bool { return plan.Busy[i].Name < plan.Busy[j].Name })
	sort.Strings(plan.None)
	return plan, nil
}

// isCache reports whether dir is a disk cache Gufo made: a folder, not a
// link to one, with Gufo's lock file in it.
func isCache(dir string) bool {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	lock, err := os.Lstat(filepath.Join(dir, cacheLock))
	return err == nil && lock.Mode().IsRegular()
}

var errCacheBusy = errors.New("a running server holds the cache")

// lockCache takes the lock a Gufo server holds on its disk cache, without
// waiting: errCacheBusy when a server has it. While the lock is held no
// server can start on the cache. The function returned gives it back.
func lockCache(dir string) (unlock func(), err error) {
	f, err := os.Open(filepath.Join(dir, cacheLock))
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		f.Close()
		if err == syscall.EWOULDBLOCK {
			return nil, errCacheBusy
		}
		return nil, fmt.Errorf("lock %s: %w", f.Name(), err)
	}
	return func() { f.Close() }, nil
}

// Bytes is the size of everything the plan deletes.
func (p ClearPlan) Bytes() int64 {
	var total int64
	for _, c := range p.Clear {
		total += c.Bytes
	}
	return total
}

// Describe prints the plan: the caches to empty with their sizes, and those
// left alone.
func (p ClearPlan) Describe(out io.Writer) {
	// A group names many models, and few of them keep a cache on disk.
	if n := len(p.None); n > 6 {
		fmt.Fprintf(out, "Nothing cached on disk for %d of the models named.\n", n)
	} else if n > 0 {
		fmt.Fprintf(out, "Nothing cached on disk for: %s.\n", list(p.None))
	}
	if len(p.Busy) > 0 {
		var names []string
		for _, c := range p.Busy {
			names = append(names, fmt.Sprintf("%s (%s)", c.Name, gigabytes(c.Bytes)))
		}
		fmt.Fprintf(out, "In use by a running server, left alone: %s. Unload the model first.\n", strings.Join(names, ", "))
	}
	if len(p.Clear) == 0 {
		fmt.Fprintln(out, "No prompt cache to delete.")
		return
	}
	fmt.Fprintf(out, "Prompt caches to delete, about %s:\n", gigabytes(p.Bytes()))
	for _, c := range p.Clear {
		why := ""
		if c.Why != "" {
			why = "  (" + c.Why + ")"
		}
		fmt.Fprintf(out, "  %-28s %9s  %s%s\n", c.Name, gigabytes(c.Bytes), c.Dir, why)
	}
}

// RunClear empties the caches the plan lists, carrying on past a failure,
// and reports those at the end. It holds each cache's lock while it deletes,
// and leaves the lock file, so a server that starts meanwhile fails instead
// of reading a cache half gone.
func RunClear(plan ClearPlan, out io.Writer) error {
	var failed []string
	for i, c := range plan.Clear {
		fmt.Fprintf(out, "[%d/%d] empty %s (of %s)\n", i+1, len(plan.Clear), c.Dir, c.Name)
		if err := emptyCache(c.Dir); err != nil {
			fmt.Fprintf(out, "  failed: %v\n", err)
			failed = append(failed, c.Name)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d of %d weren't deleted: %s", len(failed), len(plan.Clear), strings.Join(failed, ", "))
	}
	return nil
}

func emptyCache(dir string) error {
	if !isCache(dir) {
		return fmt.Errorf("%s is no longer a cache folder", dir)
	}
	unlock, err := lockCache(dir)
	if err != nil {
		return err
	}
	defer unlock()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Name() == cacheLock {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}
