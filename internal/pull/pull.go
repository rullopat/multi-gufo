// Package pull installs a stack's models with `gufo model install`, and the
// Gufo extensions that offer them with `gufo extension install`.
package pull

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
)

// Step installs one Gufo model, or the extensions some of them need.
type Step struct {
	// Names are the stack models served from this Gufo model, or from
	// models of these extensions.
	Names []string
	Model string
	// Extensions are set, and Model empty, on a step that installs or
	// updates extensions.
	Extensions []string
	Roles      []string
	// Downloads are set for a model given as a path that pull downloads:
	// Hugging Face repositories, each at one commit, fetched into Model.
	Downloads []stack.Source
	// Extension is the extension that serves a model given as a path.
	Extension string
	// Argv is nil for a model given as a path: Gufo has nothing to install.
	Argv []string
	// Env is added to the command's environment, as KEY=VALUE.
	Env []string
}

// Plan returns one step per Gufo model the named stack models use, or every
// model's without names. Stack models sharing a Gufo model share its step,
// with the union of their components. With update, each step runs `gufo
// model update` instead of install, for installed models whose pins changed.
//
// listed is Gufo's model list (gufo.ParseModelList), or nil when it isn't
// known. A model whose extension isn't installed gets a step that installs
// it first; with update, one step rebuilds the installed extensions for the
// image's Gufo before the models move. extensions is Gufo's extension list
// (gufo.ParseExtensionList), which says the same for the extension a model
// given as a path names; nil when it isn't known.
func Plan(st *stack.Stack, names []string, listed map[string]gufo.Listed, extensions map[string]gufo.Extension, interactive, update bool) ([]Step, error) {
	if len(names) == 0 {
		names = st.ModelNames()
	}
	var unknown []string
	var steps []Step
	index := map[string]int{}
	for _, name := range names {
		m, ok := st.Models[name]
		if !ok {
			unknown = append(unknown, name)
			continue
		}
		i, seen := index[m.Model]
		if !seen {
			i = len(steps)
			index[m.Model] = i
			steps = append(steps, Step{Model: m.Model})
		}
		if downloads := m.Downloads(); len(downloads) > 0 {
			steps[i].Downloads = downloads
		}
		if m.Extension != "" {
			steps[i].Extension = m.Extension
			if _, known := extensions[m.Extension]; extensions != nil && !known {
				return nil, fmt.Errorf("models.%s.extension: Gufo's registry has no extension %s (gufo extension list shows them)", name, m.Extension)
			}
		}
		steps[i].Names = append(steps[i].Names, name)
		for _, role := range m.Components {
			if !contains(steps[i].Roles, role) {
				steps[i].Roles = append(steps[i].Roles, role)
			}
		}
	}
	if len(unknown) > 0 {
		return nil, fmt.Errorf("not in the stack: %s (it has %s)",
			strings.Join(unknown, ", "), strings.Join(st.ModelNames(), ", "))
	}
	rt := gufo.NewRuntime(st.Gufo)
	for i := range steps {
		if stack.IsPath(steps[i].Model) {
			continue
		}
		if update {
			steps[i].Argv = rt.Update(steps[i].Model, interactive)
		} else {
			steps[i].Argv = rt.Install(steps[i].Model, steps[i].Roles, interactive)
		}
		steps[i].Env = rt.InstallEnv()
	}
	return append(extensionSteps(rt, steps, listed, extensions, interactive, update), steps...), nil
}

// NeedsExtensions reports whether a named model, or any without names, is
// given as a path and names its extension, so that Plan wants Gufo's
// extension list.
func NeedsExtensions(st *stack.Stack, names []string) bool {
	if len(names) == 0 {
		names = st.ModelNames()
	}
	for _, name := range names {
		if st.Models[name].Extension != "" {
			return true
		}
	}
	return false
}

// extensionSteps are the steps that install, or with update rebuild, the
// extensions behind the models of steps, in the order they first appear.
func extensionSteps(rt gufo.Runtime, steps []Step, listed map[string]gufo.Listed, extensions map[string]gufo.Extension, interactive, update bool) []Step {
	var exts []Step
	index := map[string]int{}
	for _, step := range steps {
		// The extension, and whether it is missing: Gufo's model list says
		// for a model ID, its extension list for the one a path names.
		var name string
		var missing bool
		if step.Argv != nil {
			l, ok := listed[step.Model]
			if !ok || l.Extension == "" || l.ExtensionStatus == gufo.ExtensionBuiltIn {
				continue
			}
			name, missing = l.Extension, l.ExtensionStatus == gufo.ExtensionNotInstalled
		} else {
			e, ok := extensions[step.Extension]
			if !ok || e.BuiltIn {
				continue
			}
			name, missing = e.Name, !e.Installed
		}
		// Installing takes the missing ones; updating rebuilds the others.
		if missing == update {
			continue
		}
		i, seen := index[name]
		if !seen {
			i = len(exts)
			index[name] = i
			exts = append(exts, Step{Extensions: []string{name}})
		}
		exts[i].Names = append(exts[i].Names, step.Names...)
	}
	if len(exts) == 0 {
		return nil
	}
	if update {
		// One gufo extension update rebuilds them all.
		all := Step{}
		for _, e := range exts {
			all.Extensions = append(all.Extensions, e.Extensions...)
			all.Names = append(all.Names, e.Names...)
		}
		all.Argv, all.Env = rt.ExtensionUpdate(all.Extensions, interactive), rt.InstallEnv()
		return []Step{all}
	}
	for i := range exts {
		exts[i].Argv, exts[i].Env = rt.ExtensionInstall(exts[i].Extensions[0], interactive), rt.InstallEnv()
	}
	return exts
}

// label names what a step installs.
func (s Step) label() string {
	if len(s.Extensions) > 0 {
		return "extension " + strings.Join(s.Extensions, ", ")
	}
	return s.Model
}

// Exec runs a command with the given environment additions, attached to the
// terminal.
type Exec func(argv []string, env []string) error

// Fetch downloads one source of a model given as a path into dir.
type Fetch func(src stack.Source, dir string) error

// Run runs every step, carrying on past failures so one missing download
// doesn't hold back the others, and returns an error naming the ones that
// failed. With dryRun it only prints the commands.
func Run(steps []Step, exec Exec, fetch Fetch, out io.Writer, dryRun bool) error {
	var failed []string
	installs := 0
	for i, step := range steps {
		fmt.Fprintf(out, "[%d/%d] %s (for %s)\n", i+1, len(steps), step.label(), strings.Join(step.Names, ", "))
		if step.Argv == nil && len(step.Downloads) > 0 {
			installs++
			ok := true
			for _, src := range step.Downloads {
				dir := filepath.Join(step.Model, filepath.FromSlash(src.Dir))
				what := src.Repo
				if len(src.Files) > 0 {
					what += " (" + strings.Join(src.Files, ", ") + ")"
				}
				fmt.Fprintf(out, "  download %s into %s, checking every file\n", what, dir)
				if dryRun {
					continue
				}
				if err := fetch(src, dir); err != nil {
					fmt.Fprintf(out, "  failed: %v\n", err)
					ok = false
				}
			}
			if !ok {
				failed = append(failed, step.label())
			}
			continue
		}
		if step.Argv == nil {
			fmt.Fprintf(out, "  a path: served as it is, nothing to install\n")
			continue
		}
		command := strings.Join(quoteAll(step.Argv), " ")
		if len(step.Env) > 0 {
			command = strings.Join(quoteAll(step.Env), " ") + " " + command
		}
		fmt.Fprintf(out, "  $ %s\n", command)
		installs++
		if dryRun {
			continue
		}
		if err := exec(step.Argv, step.Env); err != nil {
			fmt.Fprintf(out, "  failed: %v\n", err)
			failed = append(failed, step.label())
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d of %d steps failed: %s", len(failed), installs, strings.Join(failed, ", "))
	}
	return nil
}

func quoteAll(args []string) []string {
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = gufo.Quote(arg)
	}
	return quoted
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
