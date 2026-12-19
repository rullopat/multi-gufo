// Package pull installs a stack's models with `gufo model install`.
package pull

import (
	"fmt"
	"io"
	"strings"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
)

// Step installs one Gufo model.
type Step struct {
	// Names are the stack models served from this Gufo model.
	Names []string
	Model string
	Roles []string
	// Argv is nil for a model given as a path: there is nothing to install.
	Argv []string
	// Env is added to the command's environment, as KEY=VALUE.
	Env []string
}

// Plan returns one step per Gufo model the named stack models use, or every
// model's without names. Stack models sharing a Gufo model share its step,
// with the union of their components. With update, each step runs `gufo
// model update` instead of install, for installed models whose pins changed.
func Plan(st *stack.Stack, names []string, interactive, update bool) ([]Step, error) {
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
	return steps, nil
}

// Exec runs a command with the given environment additions, attached to the
// terminal.
type Exec func(argv []string, env []string) error

// Run runs every step, carrying on past failures so one missing download
// doesn't hold back the others, and returns an error naming the ones that
// failed. With dryRun it only prints the commands.
func Run(steps []Step, exec Exec, out io.Writer, dryRun bool) error {
	var failed []string
	installs := 0
	for i, step := range steps {
		fmt.Fprintf(out, "[%d/%d] %s (for %s)\n", i+1, len(steps), step.Model, strings.Join(step.Names, ", "))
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
			failed = append(failed, step.Model)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d of %d models failed: %s", len(failed), installs, strings.Join(failed, ", "))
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
