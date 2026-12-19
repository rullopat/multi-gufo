// Command multi-gufo downloads the Gufo models a Strix Halo machine serves
// and writes the llama-swap configuration that loads them on demand.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"golang.org/x/term"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/pull"
	"github.com/rullopat/multi-gufo/internal/stack"
	"github.com/rullopat/multi-gufo/internal/swapconfig"
)

var version = "0.1.0-dev"

const usage = `multi-gufo serves several Gufo models behind one llama-swap address.

Usage:
  multi-gufo <command> [options]

Commands:
  validate         check the stack file and show what each model uses
  pull [model...]  install the stack's models with gufo model install
  gen              write the llama-swap configuration
  version          print the version

Every command reads the stack from -f, else $MULTI_GUFO_STACK, else
multi-gufo.yaml. Run multi-gufo <command> -h for its options.
`

// Exit statuses.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	command, rest := args[0], args[1:]
	var err error
	switch command {
	case "validate":
		err = runValidate(rest, stdout, stderr)
	case "pull":
		err = runPull(rest, stdout, stderr)
	case "gen":
		err = runGen(rest, stdout, stderr)
	case "version", "--version":
		fmt.Fprintln(stdout, "multi-gufo", version)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
	default:
		fmt.Fprintf(stderr, "multi-gufo: unknown command %q\n\n%s", command, usage)
		return exitUsage
	}
	var usageErr usageError
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, flag.ErrHelp):
		return exitOK
	case errors.As(err, &usageErr):
		fmt.Fprintln(stderr, "multi-gufo:", err)
		return exitUsage
	default:
		fmt.Fprintln(stderr, "multi-gufo:", err)
		return exitError
	}
}

type usageError struct{ error }

// newFlags returns a command's flag set with the -f option every command
// takes.
func newFlags(name, synopsis string, stderr io.Writer) (*flag.FlagSet, *string) {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintf(stderr, "Usage: multi-gufo %s\n\nOptions:\n", synopsis)
		flags.PrintDefaults()
	}
	path := os.Getenv("MULTI_GUFO_STACK")
	if path == "" {
		path = "multi-gufo.yaml"
	}
	stackPath := flags.String("f", path, "stack file")
	return flags, stackPath
}

func parse(flags *flag.FlagSet, args []string) error {
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return usageError{err}
	}
	return nil
}

func load(path string, stderr io.Writer) (*stack.Stack, error) {
	st, warnings, err := stack.Load(path)
	if err != nil {
		return nil, err
	}
	for _, warning := range warnings {
		fmt.Fprintln(stderr, "warning:", warning)
	}
	return st, nil
}

func runValidate(args []string, stdout, stderr io.Writer) error {
	flags, stackPath := newFlags("validate", "validate [-f stack.yaml]", stderr)
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return usageError{fmt.Errorf("validate takes no arguments")}
	}
	st, err := load(*stackPath, stderr)
	if err != nil {
		return err
	}

	table := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "NAME\tSERVE\tGUFO MODEL\tMEMORY\tQUEUES\tEVICT COST\tTTL\tALIASES")
	var total float64
	for _, name := range st.ModelNames() {
		m := st.Models[name]
		total += m.MemoryGiB
		ttl := "-"
		if m.TTL != nil {
			ttl = fmt.Sprintf("%ds", *m.TTL)
		}
		fmt.Fprintf(table, "%s\t%s\t%s\t%g GiB\t%d\t%d\t%s\t%s\n",
			name, m.Serve, m.Model, m.MemoryGiB, m.GPUQueues, m.EvictCost, ttl, strings.Join(m.Aliases, ", "))
	}
	if err := table.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "\n%d models, %g GiB if all were loaded; %g GiB, %d GPU processes and %d GPU queues may be loaded at once.\n",
		len(st.Models), total, st.Machine.MemoryGiB, st.Machine.GPUProcesses, st.Machine.GPUQueues)
	fmt.Fprintf(stdout, "Gufo runs with %s; models are stored in %s.\n", st.Gufo.Runtime, st.Gufo.ModelsDir)
	return nil
}

func runPull(args []string, stdout, stderr io.Writer) error {
	flags, stackPath := newFlags("pull", "pull [-f stack.yaml] [-n] [model...]", stderr)
	dryRun := flags.Bool("n", false, "print the commands without running them")
	if err := parse(flags, args); err != nil {
		return err
	}
	st, err := load(*stackPath, stderr)
	if err != nil {
		return err
	}
	steps, err := pull.Plan(st, flags.Args(), isTerminal(os.Stdin))
	if err != nil {
		return usageError{err}
	}
	if !*dryRun {
		if err := os.MkdirAll(st.Gufo.ModelsDir, 0o755); err != nil {
			return err
		}
	}
	return pull.Run(steps, execAttached, stdout, *dryRun)
}

func runGen(args []string, stdout, stderr io.Writer) error {
	flags, stackPath := newFlags("gen", "gen [-f stack.yaml] [-o llama-swap.yaml]", stderr)
	output := flags.String("o", "llama-swap.yaml", "where to write the configuration; - writes it to standard output")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return usageError{fmt.Errorf("gen takes no arguments")}
	}
	st, err := load(*stackPath, stderr)
	if err != nil {
		return err
	}
	store, err := gufo.ReadStore(st.Gufo.ModelsDir)
	if err != nil {
		return err
	}
	cfg, err := swapconfig.Generate(st, store)
	if err != nil {
		return fmt.Errorf("cannot write the configuration:\n%w", err)
	}
	data, err := swapconfig.Marshal(cfg, filepath.Base(*stackPath))
	if err != nil {
		return err
	}
	for _, dir := range swapconfig.DataDirs(st) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if *output == "-" {
		_, err := stdout.Write(data)
		return err
	}
	if err := writeAtomically(*output, data); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "Wrote %s: %d models. Start llama-swap with -config %s -watch-config.\n",
		*output, len(cfg.Models), *output)
	return nil
}

// writeAtomically replaces path in one rename, so llama-swap watching it
// never reads half a file.
func writeAtomically(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func execAttached(argv []string, env []string) error {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), env...)
	return cmd.Run()
}

func isTerminal(f *os.File) bool {
	return term.IsTerminal(int(f.Fd()))
}
