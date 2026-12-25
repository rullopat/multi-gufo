package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"text/tabwriter"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/measure"
	"github.com/rullopat/multi-gufo/internal/sets"
	"github.com/rullopat/multi-gufo/internal/stack"
	"github.com/rullopat/multi-gufo/internal/swapconfig"
)

func runSets(args []string, stdout, stderr io.Writer) error {
	flags, stackPath := newFlags("sets", "sets [-f stack.yaml] [-all] [-n count]", stderr)
	all := flags.Bool("all", false, "every model in the stack, not only those installed (which gen serves)")
	count := flags.Int("n", 20, "list at most this many sets; 0 lists them all")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return usageError{fmt.Errorf("sets takes no arguments")}
	}
	if *count < 0 {
		return usageError{fmt.Errorf("-n must be 0 or more")}
	}
	st, err := load(*stackPath, stderr)
	if err != nil {
		return err
	}
	if !*all {
		store, err := gufo.ReadStore(st.Gufo.ModelsDir)
		if err != nil {
			return err
		}
		if st, err = installedOnly(st, store, stderr); err != nil {
			return fmt.Errorf("%w (-all lists the sets of every model in the stack)", err)
		}
	}
	plan, err := sets.New(st)
	if err != nil {
		return err
	}
	printSets(stdout, st, plan, *count)
	return nil
}

// printSets writes the plan: the sets no other model fits beside, tightest
// first, then the models that never load together.
func printSets(out io.Writer, st *stack.Stack, plan *sets.Plan, count int) {
	fmt.Fprintf(out, "Of %d models, %d sets fit what may be loaded at once (%s, %d GPU processes, %d GPU queues);\n",
		len(st.Models), plan.Fitting, gibString(plan.Pools[swapconfig.PoolMemory]),
		plan.Pools[swapconfig.PoolGPU], plan.Pools[swapconfig.PoolQueues])
	fmt.Fprintf(out, "%d of them take no other model. Tightest first; * leaves less than %s free:\n\n",
		len(plan.Maximal), gibString(sets.TightMiB))
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "FREE\tMEMORY\tPROCESSES\tQUEUES\tMODELS")
	shown := plan.Maximal
	if count > 0 && len(shown) > count {
		shown = shown[:count]
	}
	for _, s := range shown {
		mark := ""
		if plan.Tight(s) {
			mark = " *"
		}
		fmt.Fprintf(table, "%s%s\t%s\t%d\t%d\t%s\n", gibString(plan.FreeMiB(s)), mark,
			gibString(s.Use[swapconfig.PoolMemory]), s.Use[swapconfig.PoolGPU], s.Use[swapconfig.PoolQueues],
			strings.Join(s.Models, ", "))
	}
	_ = table.Flush()
	if rest := len(plan.Maximal) - len(shown); rest > 0 {
		fmt.Fprintf(out, "... and %d more (-n 0 lists them all).\n", rest)
	}
	if len(plan.Apart) == 0 {
		fmt.Fprintln(out, "\nEvery two models fit together.")
		return
	}
	fmt.Fprintln(out, "\nNever loaded together: llama-swap unloads one to load the other.")
	table = tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	for _, name := range st.ModelNames() {
		if apart := plan.Apart[name]; len(apart) > 0 {
			fmt.Fprintf(table, "  %s\t%s\n", name, strings.Join(apart, ", "))
		}
	}
	_ = table.Flush()
}

// gibString writes MiB as GiB, with a decimal only when needed.
func gibString(mib int) string {
	return strconv.FormatFloat(float64(mib)/1024, 'f', -1, 64) + " GiB"
}

// measureSets loads the installed models' sets together, tightest first,
// and reports those that may not fit.
func measureSets(st *stack.Stack, loadOnly bool, count int, stdout, stderr io.Writer) error {
	store, err := gufo.ReadStore(st.Gufo.ModelsDir)
	if err != nil {
		return err
	}
	if st, err = installedOnly(st, store, stderr); err != nil {
		return err
	}
	plan, err := sets.New(st)
	if err != nil {
		return err
	}
	// A model alone is what measure without -sets loads.
	var chosen [][]string
	for _, s := range plan.Maximal {
		if len(s.Models) > 1 && (count == 0 || len(chosen) < count) {
			chosen = append(chosen, s.Models)
		}
	}
	if len(chosen) == 0 {
		fmt.Fprintln(stdout, "No two models are loaded together: measure without -sets covers each alone.")
		return nil
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	results, runErr := measure.RunSets(ctx, st, store, chosen, measure.Options{
		Host: measure.Host{Root: "/"}, LoadOnly: loadOnly, Progress: stderr,
	})
	failed := printSetMeasurements(stdout, st, results)
	if runErr != nil {
		return runErr
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d sets may not fit: lower what they load (context, sessions, cache) or raise the models' memory_gib or gpu_queues", failed, len(results))
	}
	return nil
}

// printSetMeasurements writes one line per set and the problems after the
// table, and returns how many sets have problems.
func printSetMeasurements(out io.Writer, st *stack.Stack, results []measure.SetResult) int {
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "SET\tDECLARED\tTOOK\tQUEUES\tBUSY AT IDLE\tRESULT")
	failed := 0
	var details []string
	for _, r := range results {
		busy := "-"
		if r.BusyIdle >= 0 {
			busy = strconv.Itoa(r.BusyIdle) + "%"
		}
		result := "fits"
		if problems := r.Problems(st); len(problems) > 0 {
			failed++
			result = fmt.Sprintf("%d problems", len(problems))
			if len(problems) == 1 {
				result = "1 problem"
			}
			details = append(details, strings.Join(r.Models, ", ")+":\n    "+strings.Join(problems, "\n    "))
		}
		fmt.Fprintf(table, "%s\t%s\t%.1f GiB\t%d\t%s\t%s\n", strings.Join(r.Models, ", "),
			gibString(r.DeclaredMiB), float64(r.Peak())/(1<<30), r.Queues, busy, result)
	}
	_ = table.Flush()
	fmt.Fprintln(out, "\nTOOK is the most GTT and VRAM or the most MemAvailable fell, plus the prompt state still to fill.")
	if len(details) > 0 {
		fmt.Fprintf(out, "\n%s\n", strings.Join(details, "\n"))
	}
	return failed
}
