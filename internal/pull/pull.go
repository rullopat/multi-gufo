// Package pull installs a stack's models with `gufo model install`, and the
// Gufo extensions that offer them with `gufo extension install`.
package pull

import (
	"fmt"
	"io"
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
	// Source is set for a model given as a path that pull downloads: a
	// Hugging Face repository at one commit, fetched into Model.
	Source string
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
// image's Gufo before the models move.
func Plan(st *stack.Stack, names []string, listed map[string]gufo.Listed, interactive, update bool) ([]Step, error) {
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
		if m.Source != "" {
			steps[i].Source = m.Source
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
	return append(extensionSteps(rt, steps, listed, interactive, update), steps...), nil
}

// extensionSteps are the steps that install, or with update rebuild, the
// extensions behind the models of steps, in the order they first appear.
func extensionSteps(rt gufo.Runtime, steps []Step, listed map[string]gufo.Listed, interactive, update bool) []Step {
	var exts []Step
	index := map[string]int{}
	for _, step := range steps {
		l, ok := listed[step.Model]
		if step.Argv == nil || !ok || l.Extension == "" || l.ExtensionStatus == gufo.ExtensionBuiltIn {
			continue
		}
		// Installing takes the missing ones; updating rebuilds the others.
		if (l.ExtensionStatus == gufo.ExtensionNotInstalled) == update {
			continue
		}
		i, seen := index[l.Extension]
		if !seen {
			i = len(exts)
			index[l.Extension] = i
			exts = append(exts, Step{Extensions: []string{l.Extension}})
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

// Fetch downloads a model given as a path from its source into its directory.
type Fetch func(source, dir string) error

// Run runs every step, carrying on past failures so one missing download
// doesn't hold back the others, and returns an error naming the ones that
// failed. With dryRun it only prints the commands.
func Run(steps []Step, exec Exec, fetch Fetch, out io.Writer, dryRun bool) error {
	var failed []string
	installs := 0
	for i, step := range steps {
		fmt.Fprintf(out, "[%d/%d] %s (for %s)\n", i+1, len(steps), step.label(), strings.Join(step.Names, ", "))
		if step.Argv == nil && step.Source != "" {
			fmt.Fprintf(out, "  download %s into %s, checking every file\n", step.Source, step.Model)
			installs++
			if dryRun {
				continue
			}
			if err := fetch(step.Source, step.Model); err != nil {
				fmt.Fprintf(out, "  failed: %v\n", err)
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
