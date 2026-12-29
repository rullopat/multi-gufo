package pull

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
)

// Removal is one download that keep deletes: a Gufo model, or the folder of
// a model given as a path that pull downloaded.
type Removal struct {
	// Names are the stack models served from it.
	Names []string
	// Model is the Gufo model ID, or the folder.
	Model string
	// Argv removes a Gufo model; nil for a folder, which is deleted.
	Argv []string
	// Env is added to the command's environment, as KEY=VALUE.
	Env []string
	// Bytes is the size of its files on this machine. Gufo stores a file
	// that two models share once, so removing one of them frees less.
	Bytes int64
}

// KeepPlan is what keeping only some of a stack's models means on this
// machine.
type KeepPlan struct {
	// Kept are the stack models to keep that are installed, and Missing
	// those that aren't.
	Kept, Missing []string
	// Remove are the downloads to delete.
	Remove []Removal
	// Shared are stack models that aren't kept by name but stay, since a
	// kept model is served from the same download.
	Shared []string
	// Yours are stack models given as a path without a source: pull
	// couldn't download them again, so keep leaves them.
	Yours []string
	// Foreign are the IDs of models in Gufo's store that the stack doesn't
	// list: keep leaves them.
	Foreign []string
	// Caches is the size of the prompt caches on disk of the models to
	// delete: keep leaves them, and clear -unused deletes them afterwards.
	Caches int64
}

// PlanKeep says what to delete so that, of the stack's models, only keep
// stay installed. keep holds model names (stack.Expand). It deletes nothing
// itself, and fails when a folder it would delete holds something else that
// must stay.
func PlanKeep(st *stack.Stack, keep []string, store *gufo.Store) (KeepPlan, error) {
	var plan KeepPlan
	kept := map[string]bool{}
	keptDownloads := map[string]bool{}
	for _, name := range keep {
		m, ok := st.Models[name]
		if !ok {
			return plan, fmt.Errorf("%s is not a model of this stack", name)
		}
		if kept[name] {
			continue
		}
		kept[name] = true
		keptDownloads[m.Model] = true
		if installed(m, store) {
			plan.Kept = append(plan.Kept, name)
		} else {
			plan.Missing = append(plan.Missing, name)
		}
	}
	sort.Strings(plan.Kept)
	sort.Strings(plan.Missing)

	rt := gufo.NewRuntime(st.Gufo)
	listed := map[string]bool{}
	index := map[string]int{}
	for _, name := range st.ModelNames() {
		m := st.Models[name]
		listed[m.Model] = true
		switch {
		case kept[name]:
		case keptDownloads[m.Model]:
			if installed(m, store) {
				plan.Shared = append(plan.Shared, name)
			}
		case !onDisk(m, store):
		case stack.IsPath(m.Model) && len(m.Downloads()) == 0:
			plan.Yours = append(plan.Yours, name)
		default:
			if i, seen := index[m.Model]; seen {
				plan.Remove[i].Names = append(plan.Remove[i].Names, name)
				continue
			}
			r := Removal{Names: []string{name}, Model: m.Model}
			if stack.IsPath(m.Model) {
				r.Bytes = dirSize(m.Model)
			} else {
				r.Argv = rt.Remove(m.Model)
				r.Env = rt.InstallEnv()
				r.Bytes = dirSize(filepath.Join(store.Dir, filepath.FromSlash(m.Model)))
			}
			index[m.Model] = len(plan.Remove)
			plan.Remove = append(plan.Remove, r)
		}
	}
	for _, m := range store.Models {
		if !listed[m.ID] {
			plan.Foreign = append(plan.Foreign, m.ID)
		}
	}
	for _, r := range plan.Remove {
		for _, name := range r.Names {
			if dir := filepath.Join(st.Gufo.DataDir, name, "cache"); isCache(dir) {
				plan.Caches += dirSize(dir)
			}
		}
	}
	sort.Strings(plan.Foreign)

	// A folder is deleted whole, so it must hold nothing else, and be
	// inside no other model's folder.
	var always []string
	for _, dir := range []string{st.Gufo.ModelsDir, st.Gufo.DataDir} {
		if dir != "" {
			always = append(always, dir)
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		always = append(always, home)
	}
	if dir, err := os.Getwd(); err == nil {
		always = append(always, dir)
	}
	for _, r := range plan.Remove {
		if r.Argv != nil {
			continue
		}
		var others []string
		for _, name := range st.ModelNames() {
			if m := st.Models[name]; stack.IsPath(m.Model) && m.Model != r.Model {
				others = append(others, m.Model)
			}
		}
		if err := deletable(r.Model, always, others); err != nil {
			return plan, fmt.Errorf("keep won't delete the folder of %s: %w", strings.Join(r.Names, ", "), err)
		}
	}
	return plan, nil
}

// installed reports whether a model can be served: its weights are here.
func installed(m stack.Model, store *gufo.Store) bool {
	return store.Has(m.Weights())
}

// onDisk reports whether a model has files to delete: installed, or a
// folder that a download left unfinished.
func onDisk(m stack.Model, store *gufo.Store) bool {
	return store.Has(m.Model)
}

// deletable returns why a folder must not be deleted: it isn't a folder
// well below the root, a path that must stay (always, or another model's
// folder) is it or is inside it, or it is inside another model's folder.
func deletable(dir string, always, others []string) error {
	clean := filepath.Clean(dir)
	if !filepath.IsAbs(clean) {
		return fmt.Errorf("%s isn't an absolute path", dir)
	}
	if strings.Count(clean, string(filepath.Separator)) < 2 {
		return fmt.Errorf("%s is too close to the root", dir)
	}
	info, err := os.Lstat(clean)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s isn't a folder", dir)
	}
	for _, p := range append(append([]string{}, always...), others...) {
		if within(filepath.Clean(p), clean) {
			return fmt.Errorf("%s holds %s", dir, p)
		}
	}
	for _, p := range others {
		if within(clean, filepath.Clean(p)) {
			return fmt.Errorf("%s is inside %s, another model's folder", dir, p)
		}
	}
	return nil
}

// within reports whether path is dir or lies under it.
func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// dirSize adds up the regular files under dir; what it can't read counts as
// nothing.
func dirSize(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

// Bytes is the size of everything the plan deletes.
func (p KeepPlan) Bytes() int64 {
	var total int64
	for _, r := range p.Remove {
		total += r.Bytes
	}
	return total
}

// Describe prints the plan: what stays, what goes and how much it frees.
func (p KeepPlan) Describe(out io.Writer) {
	fmt.Fprintf(out, "Keeping %d installed models: %s.\n", len(p.Kept), list(p.Kept))
	if len(p.Missing) > 0 {
		fmt.Fprintf(out, "Not installed, though named to keep: %s. multi-gufo pull downloads them.\n", list(p.Missing))
	}
	if len(p.Shared) > 0 {
		fmt.Fprintf(out, "Staying too, served from a kept model's files: %s.\n", list(p.Shared))
	}
	if len(p.Yours) > 0 {
		fmt.Fprintf(out, "Left alone, given as a path with no source to download it from again: %s.\n", list(p.Yours))
	}
	if len(p.Foreign) > 0 {
		fmt.Fprintf(out, "Left alone, in Gufo's store but not in this stack: %s.\n", list(p.Foreign))
	}
	if len(p.Remove) == 0 {
		fmt.Fprintln(out, "Nothing to delete: no other model of the stack is installed.")
		return
	}
	fmt.Fprintf(out, "To delete, about %s:\n", gigabytes(p.Bytes()))
	for _, r := range p.Remove {
		how := "gufo model remove " + r.Model
		if r.Argv == nil {
			how = "the folder " + r.Model
		}
		fmt.Fprintf(out, "  %-28s %9s  %s\n", strings.Join(r.Names, ", "), gigabytes(r.Bytes), how)
	}
	if p.Caches > 0 {
		fmt.Fprintf(out, "Their prompt caches on disk stay, %s: multi-gufo clear -unused deletes them afterwards.\n", gigabytes(p.Caches))
	}
}

// RunKeep deletes what the plan lists, carrying on past a failure, and
// reports those at the end.
func RunKeep(plan KeepPlan, exec Exec, out io.Writer) error {
	var failed []string
	for i, r := range plan.Remove {
		names := strings.Join(r.Names, ", ")
		if r.Argv == nil {
			fmt.Fprintf(out, "[%d/%d] delete the folder %s (of %s)\n", i+1, len(plan.Remove), r.Model, names)
			if err := os.RemoveAll(r.Model); err != nil {
				fmt.Fprintf(out, "  failed: %v\n", err)
				failed = append(failed, names)
			}
			continue
		}
		fmt.Fprintf(out, "[%d/%d] %s (of %s)\n", i+1, len(plan.Remove), r.Model, names)
		command := strings.Join(quoteAll(r.Argv), " ")
		if len(r.Env) > 0 {
			command = strings.Join(quoteAll(r.Env), " ") + " " + command
		}
		fmt.Fprintf(out, "  $ %s\n", command)
		if err := exec(r.Argv, r.Env); err != nil {
			fmt.Fprintf(out, "  failed: %v\n", err)
			failed = append(failed, names)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d of %d weren't deleted: %s", len(failed), len(plan.Remove), strings.Join(failed, "; "))
	}
	return nil
}

func list(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

func gigabytes(n int64) string {
	return fmt.Sprintf("%.1f GB", float64(n)/1e9)
}
