// Command multi-gufo downloads the Gufo models a Strix Halo machine serves
// and writes the llama-swap configuration that loads them on demand.
package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"golang.org/x/term"

	"github.com/rullopat/multi-gufo/internal/clients"
	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/hub"
	"github.com/rullopat/multi-gufo/internal/measure"
	"github.com/rullopat/multi-gufo/internal/pull"
	"github.com/rullopat/multi-gufo/internal/service"
	"github.com/rullopat/multi-gufo/internal/stack"
	"github.com/rullopat/multi-gufo/internal/swapconfig"
)

var version = "0.10.0-dev"

const usage = `multi-gufo serves several Gufo models behind one llama-swap address.

Usage:
  multi-gufo <command> [options]

Commands:
  validate         check the stack file and show what each model uses
  pull [name...]   install models or groups with gufo model install
  keep name...     delete the installed models that aren't these models or groups
  clear name...    delete the prompt caches on disk of these models or groups
  gen              write the llama-swap configuration
  measure [name...]
                   load each model alone and measure its memory and GPU queues
  sets             list the sets of models llama-swap may keep loaded together
  service          print or install the systemd user unit that runs llama-swap
  clients          write a guide for clients: the URL, model names and routes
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
	case "keep":
		err = runKeep(rest, stdout, stderr)
	case "clear":
		err = runClear(rest, stdout, stderr)
	case "gen":
		err = runGen(rest, stdout, stderr)
	case "measure":
		err = runMeasure(rest, stdout, stderr)
	case "sets":
		err = runSets(rest, stdout, stderr)
	case "service":
		err = runService(rest, stdout, stderr)
	case "clients":
		err = runClients(rest, stdout, stderr)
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
	flags, stackPath := newFlags("pull", "pull [-f stack.yaml] [-n] [-update] [model or group...]", stderr)
	dryRun := flags.Bool("n", false, "print the commands without running them")
	update := flags.Bool("update", false, "run gufo model update: move installed models to the files the image's Gufo pins")
	if err := parse(flags, args); err != nil {
		return err
	}
	st, err := load(*stackPath, stderr)
	if err != nil {
		return err
	}
	// Fail on a name not in the stack before asking Gufo anything.
	names, err := st.Expand(flags.Args())
	if err != nil {
		return usageError{err}
	}
	if flags.NArg() == 0 && len(st.Groups) > 0 {
		if _, ok := st.Groups[stack.DefaultGroup]; ok {
			fmt.Fprintf(stderr, "Pulling the %s group: %s.\n", stack.DefaultGroup, strings.Join(names, ", "))
		}
	}
	if !*dryRun {
		if err := os.MkdirAll(st.Gufo.ModelsDir, 0o755); err != nil {
			return err
		}
	}
	// Which extension offers each model, and whether it is installed. Without
	// it pull still installs the models; those of missing extensions fail.
	listed, err := listModels(st)
	if err != nil {
		fmt.Fprintf(stderr, "multi-gufo: can't tell which Gufo extensions the models need, so none are installed or updated: %v\n", err)
	}
	// The same for the extension a model given as a path names: Gufo's model
	// list doesn't have those models.
	var extensions map[string]gufo.Extension
	if listed != nil && pull.NeedsExtensions(st, names) {
		if extensions, err = listExtensions(st); err != nil {
			fmt.Fprintf(stderr, "multi-gufo: can't tell which Gufo extensions are installed, so those of models given as a path aren't installed or updated: %v\n", err)
		}
	}
	steps, err := pull.Plan(st, names, listed, extensions, isTerminal(os.Stdin), *update)
	if err != nil {
		return usageError{err}
	}
	return pull.Run(steps, execAttached, func(src stack.Source, dir string) error {
		return fetchModel(src, dir, stdout)
	}, stdout, *dryRun)
}

// runKeep deletes the stack's installed models that aren't named: what a
// machine holds after trying more models than it serves.
func runKeep(args []string, stdout, stderr io.Writer) error {
	flags, stackPath := newFlags("keep", "keep [-f stack.yaml] [-n] [-y] <model or group>...", stderr)
	dryRun := flags.Bool("n", false, "list what would be deleted, and delete nothing")
	yes := flags.Bool("y", false, "delete without asking")
	if err := parse(flags, args); err != nil {
		return err
	}
	// Never the default group: a command that deletes takes no default.
	if flags.NArg() == 0 {
		return usageError{errors.New("keep needs the models or groups to keep: multi-gufo keep NAME...")}
	}
	st, err := load(*stackPath, stderr)
	if err != nil {
		return err
	}
	names, err := st.Expand(flags.Args())
	if err != nil {
		return usageError{err}
	}
	store, err := gufo.ReadStore(st.Gufo.ModelsDir)
	if err != nil {
		return err
	}
	plan, err := pull.PlanKeep(st, names, store)
	if err != nil {
		return err
	}
	plan.Describe(stdout)
	if len(plan.Remove) == 0 || *dryRun {
		return nil
	}
	if !*yes {
		ok, err := confirm(fmt.Sprintf("Delete these %d? [y/N] ", len(plan.Remove)), stdout)
		if err != nil {
			return fmt.Errorf("keep asks before it deletes, and %w", err)
		}
		if !ok {
			fmt.Fprintln(stdout, "Nothing deleted.")
			return nil
		}
	}
	err = pull.RunKeep(plan, removeModel, stdout)
	fmt.Fprintln(stdout, "Run multi-gufo gen next: llama-swap offers a deleted model until its configuration is written again.")
	return err
}

// runClear deletes prompt caches on disk: those of the models named, and
// with -unused those no installed model of the stack owns.
func runClear(args []string, stdout, stderr io.Writer) error {
	flags, stackPath := newFlags("clear", "clear [-f stack.yaml] [-n] [-y] [-unused] [model or group]...", stderr)
	dryRun := flags.Bool("n", false, "list what would be deleted, and delete nothing")
	yes := flags.Bool("y", false, "delete without asking")
	unused := flags.Bool("unused", false, "the caches no installed model of the stack owns: a deleted model's, or one under a name the stack no longer has")
	if err := parse(flags, args); err != nil {
		return err
	}
	// Never the default group: a command that deletes takes no default.
	if flags.NArg() == 0 && !*unused {
		return usageError{errors.New("clear needs the models or groups whose prompt caches to delete, or -unused: multi-gufo clear NAME...")}
	}
	st, err := load(*stackPath, stderr)
	if err != nil {
		return err
	}
	var names []string
	if flags.NArg() > 0 {
		if names, err = st.Expand(flags.Args()); err != nil {
			return usageError{err}
		}
	}
	store, err := gufo.ReadStore(st.Gufo.ModelsDir)
	if err != nil {
		return err
	}
	plan, err := pull.PlanClear(st, names, *unused, store)
	if err != nil {
		return err
	}
	plan.Describe(stdout)
	if *dryRun {
		return nil
	}
	// A cache in use is work clear was asked for and didn't do.
	var busy error
	if len(plan.Busy) > 0 {
		busy = fmt.Errorf("%d prompt caches are in use by a running server and were left", len(plan.Busy))
	}
	if len(plan.Clear) == 0 {
		return busy
	}
	if !*yes {
		ok, err := confirm(fmt.Sprintf("Delete these %d? [y/N] ", len(plan.Clear)), stdout)
		if err != nil {
			return fmt.Errorf("clear asks before it deletes, and %w", err)
		}
		if !ok {
			fmt.Fprintln(stdout, "Nothing deleted.")
			return nil
		}
	}
	if err := pull.RunClear(plan, stdout); err != nil {
		return err
	}
	return busy
}

// removeModel runs a command that removes a Gufo model. A variable, so tests
// can answer without Gufo.
var removeModel pull.Exec = execAttached

var errNoTerminal = errors.New("there is no terminal to ask on: -y deletes without asking, -n only lists")

// confirm asks a yes or no question on the terminal, for keep and clear;
// anything but y or yes is no. Without a terminal there is nobody to ask,
// which is an error. A variable, so tests can answer.
var confirm = func(question string, out io.Writer) (bool, error) {
	if !isTerminal(os.Stdin) {
		return false, errNoTerminal
	}
	fmt.Fprint(out, question)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}

// fetchModel downloads one Hugging Face source of a model given as a path
// into dir. A variable, so tests can answer without the network.
var fetchModel = func(source stack.Source, dir string, out io.Writer) error {
	src, err := hub.ParseSource(source.Repo)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	c := hub.Client{Endpoint: os.Getenv("HF_ENDPOINT"), Token: hfToken(), Out: out}
	n, err := c.DownloadFiles(context.Background(), src, source.Files, dir)
	if err == nil {
		fmt.Fprintf(out, "  %s is at %s (%.1f GiB downloaded)\n", dir, src, float64(n)/(1<<30))
	}
	return err
}

// hfToken is HF_TOKEN, else the token Hugging Face's own login saved.
func hfToken() string {
	if token := os.Getenv("HF_TOKEN"); token != "" {
		return token
	}
	path := os.Getenv("HF_TOKEN_PATH")
	if path == "" {
		home := os.Getenv("HF_HOME")
		if home == "" {
			cache, err := os.UserCacheDir()
			if err != nil {
				return ""
			}
			home = filepath.Join(cache, "huggingface")
		}
		path = filepath.Join(home, "token")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// installedOnly returns the stack cut down to the models on this machine,
// warning about the others: the stack can list more models than are pulled.
func installedOnly(st *stack.Stack, store *gufo.Store, stderr io.Writer) (*stack.Stack, error) {
	var have, missing []string
	for _, name := range st.ModelNames() {
		if store.Has(st.Models[name].Weights()) {
			have = append(have, name)
		} else {
			missing = append(missing, name)
		}
	}
	if len(have) == 0 {
		return nil, fmt.Errorf("none of the stack's %d models is installed yet: multi-gufo pull NAME... installs some, multi-gufo pull all of them", len(missing))
	}
	only := st.Only(have)
	if len(missing) > 0 {
		fmt.Fprintf(stderr, "multi-gufo: %d of %d models are installed; left out until pulled: %s\n",
			len(have), len(st.Models), strings.Join(missing, ", "))
	}
	for _, name := range st.LlamaSwap.Preload {
		if _, ok := only.Models[name]; !ok {
			fmt.Fprintf(stderr, "multi-gufo: llama_swap.preload: %s isn't installed, so it isn't preloaded\n", name)
		}
	}
	return only, nil
}

// listModels asks Gufo for its models, those of registry extensions
// included. A variable, so tests can answer without Gufo.
var listModels = func(st *stack.Stack) (map[string]gufo.Listed, error) {
	rt := gufo.NewRuntime(st.Gufo)
	out, err := gufoOutput(rt, rt.ModelList())
	if err != nil {
		return nil, fmt.Errorf("gufo model list: %w", err)
	}
	return gufo.ParseModelList(out)
}

// listExtensions asks Gufo for its extensions and which are installed. A
// variable, so tests can answer without Gufo.
var listExtensions = func(st *stack.Stack) (map[string]gufo.Extension, error) {
	rt := gufo.NewRuntime(st.Gufo)
	out, err := gufoOutput(rt, rt.ExtensionList())
	if err != nil {
		return nil, fmt.Errorf("gufo extension list: %w", err)
	}
	return gufo.ParseExtensionList(out)
}

// gufoOutput runs a Gufo command and returns what it printed; a failure
// carries the last line of its standard error.
func gufoOutput(rt gufo.Runtime, argv []string) ([]byte, error) {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = append(os.Environ(), rt.InstallEnv()...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			lines := strings.Split(msg, "\n")
			err = fmt.Errorf("%w: %s", err, lines[len(lines)-1])
		}
		return nil, err
	}
	return out, nil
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
	if st, err = installedOnly(st, store, stderr); err != nil {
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
	// llama-swap -watch-config reloads on any write, unloading every model:
	// leave an identical file alone.
	if old, err := os.ReadFile(*output); err == nil && bytes.Equal(old, data) {
		fmt.Fprintf(stderr, "%s is up to date: %d models.\n", *output, len(cfg.Models))
		return nil
	}
	if err := writeAtomically(*output, data); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "Wrote %s: %d models. Start llama-swap with -config %s -watch-config.\n",
		*output, len(cfg.Models), *output)
	return nil
}

func runMeasure(args []string, stdout, stderr io.Writer) error {
	flags, stackPath := newFlags("measure", "measure [-f stack.yaml] [-load-only] [-write] [model or group...]\n       multi-gufo measure -sets [-f stack.yaml] [-load-only] [-n count]", stderr)
	loadOnly := flags.Bool("load-only", false, "send no request: faster, but misses what requests add (video's weights load only for a render)")
	write := flags.Bool("write", false, "write the proposed memory_gib and gpu_queues into the stack file")
	setsMode := flags.Bool("sets", false, "load together each set of models that multi-gufo sets lists, instead of each model alone")
	count := flags.Int("n", 0, "with -sets, measure at most this many sets, tightest first; 0 measures them all")
	if err := parse(flags, args); err != nil {
		return err
	}
	if *count < 0 {
		return usageError{fmt.Errorf("-n must be 0 or more")}
	}
	if *setsMode && (*write || flags.NArg() > 0) {
		return usageError{fmt.Errorf("-sets takes no -write and no names: it checks the stack's figures together")}
	}
	if !*setsMode && *count > 0 {
		return usageError{fmt.Errorf("-n goes with -sets")}
	}
	st, err := load(*stackPath, stderr)
	if err != nil {
		return err
	}
	if *setsMode {
		return measureSets(st, *loadOnly, *count, stdout, stderr)
	}
	var names []string
	if flags.NArg() > 0 {
		if names, err = st.Expand(flags.Args()); err != nil {
			return usageError{err}
		}
	}
	store, err := gufo.ReadStore(st.Gufo.ModelsDir)
	if err != nil {
		return err
	}
	// Without names, measure what is installed; a name not installed fails.
	if flags.NArg() == 0 {
		if st, err = installedOnly(st, store, stderr); err != nil {
			return err
		}
	}
	// Ctrl-C stops the model being measured before multi-gufo exits.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	results, runErr := measure.Run(ctx, st, store, names, measure.Options{
		Host: measure.Host{Root: "/"}, LoadOnly: *loadOnly, Progress: stderr,
	})
	updates := printMeasurements(stdout, st, results)
	if *write && len(updates) > 0 {
		if err := measure.WriteBack(*stackPath, updates); err != nil {
			return err
		}
		fmt.Fprintf(stderr, "Wrote memory_gib and gpu_queues for %d models into %s; run multi-gufo gen next.\n",
			len(updates), *stackPath)
	}
	if runErr != nil {
		return runErr
	}
	failed := 0
	for _, r := range results {
		if r.Err != nil {
			failed++
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d models failed", failed, len(results))
	}
	return nil
}

// printMeasurements writes the results as a table and returns the stack
// updates the successful ones propose.
func printMeasurements(out io.Writer, st *stack.Stack, results []measure.Result) map[string]measure.Update {
	const gib = 1 << 30
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "NAME\tLOAD\tGTT+VRAM\tWITH FILE\tMEMAVAILABLE DROP\tSTATE TO FILL\tQUEUES\tMEMORY_GIB\tGPU_QUEUES\tNOTE")
	updates := map[string]measure.Update{}
	today := time.Now().Format("2006-01-02")
	for _, r := range results {
		m := st.Models[r.Name]
		if r.Err != nil {
			fmt.Fprintf(table, "%s\t-\t-\t-\t-\t-\t-\t%g\t%d\tfailed: %v\n", r.Name, m.MemoryGiB, m.GPUQueues, r.Err)
			continue
		}
		memory, queues := measure.Propose(r, m)
		fmt.Fprintf(table, "%s\t%.1fs\t%.1f GiB\t%.1f GiB\t%.1f GiB\t%.1f GiB\t%d\t%g -> %g\t%d -> %d\t%s\n",
			r.Name, r.Load.Seconds(), float64(r.PeakGPU)/gib, float64(r.PeakWithFile)/gib, float64(r.PeakMemDrop)/gib, float64(r.Outstanding)/gib, r.Queues,
			m.MemoryGiB, memory, m.GPUQueues, queues, r.Note)
		updates[r.Name] = measure.Update{MemoryGiB: memory, GPUQueues: queues,
			Comment: fmt.Sprintf("# multi-gufo measure %s: needs %.1f GiB, %d queues", today, float64(r.Peak())/gib, r.Queues)}
	}
	_ = table.Flush()
	fmt.Fprintf(out, "\nMEMORY_GIB is the larger of GTT+VRAM and the MemAvailable drop, with the prompt state\nstill to fill and any cache.ram_gib; or WITH FILE, GTT+VRAM and the weights' file mapped\nwhile the model loads, when that is more. Plus %d%% (at most %d GiB), rounded up.\n",
		int(measure.Headroom*100), measure.MaxHeadroomGiB)
	return updates
}

// writeAtomically replaces path in one rename, so llama-swap watching it
// never reads half a file.
func runService(args []string, stdout, stderr io.Writer) error {
	flags, stackPath := newFlags("service", "service [-f stack.yaml] [-config llama-swap.yaml] [-llama-swap PATH] [-listen ADDR] [-install]", stderr)
	config := flags.String("config", "llama-swap.yaml", "the configuration gen writes")
	binary := flags.String("llama-swap", "", "the llama-swap binary (default: llama-swap on PATH, else next to multi-gufo)")
	listen := flags.String("listen", service.DefaultListen, "address llama-swap listens on")
	install := flags.Bool("install", false, "write the unit to ~/.config/systemd/user and enable it")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return usageError{fmt.Errorf("service takes no arguments")}
	}
	if _, err := load(*stackPath, stderr); err != nil {
		return err
	}
	if *binary == "" {
		*binary = findLlamaSwap()
		if *binary == "" {
			return usageError{fmt.Errorf("llama-swap is neither on PATH nor next to multi-gufo: give -llama-swap")}
		}
	}
	o := service.Options{Listen: *listen}
	var err error
	for _, p := range []struct {
		dst *string
		src string
	}{{&o.LlamaSwap, *binary}, {&o.Config, *config}, {&o.Stack, *stackPath}} {
		if *p.dst, err = filepath.Abs(p.src); err != nil {
			return err
		}
	}
	if _, err := os.Stat(o.LlamaSwap); err != nil {
		return usageError{fmt.Errorf("llama-swap: %w", err)}
	}
	warnings, err := o.Check()
	if err != nil {
		return usageError{err}
	}
	for _, w := range warnings {
		fmt.Fprintln(stderr, "warning:", w)
	}
	if _, err := os.Stat(o.Config); err != nil {
		fmt.Fprintf(stderr, "warning: %s doesn't exist yet: run multi-gufo gen before starting the service\n", o.Config)
	}
	unit := service.Unit(o)
	if !*install {
		_, err := io.WriteString(stdout, unit)
		return err
	}
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(home, ".config")
	}
	dir = filepath.Join(dir, "systemd", "user")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, service.Name)
	if err := writeAtomically(path, []byte(unit)); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "Wrote %s.\n", path)
	for _, argv := range [][]string{{"systemctl", "--user", "daemon-reload"}, {"systemctl", "--user", "enable", service.Name}} {
		if err := execAttached(argv, nil); err != nil {
			return fmt.Errorf("%s: %w", strings.Join(argv, " "), err)
		}
	}
	fmt.Fprintf(stderr, "Enabled. Start it now with: systemctl --user start %s\n", service.Name)
	if !lingering() {
		fmt.Fprintln(stderr, "It starts at login only. To start it at boot, with nobody logged in: loginctl enable-linger")
	}
	return nil
}

func runClients(args []string, stdout, stderr io.Writer) error {
	flags, stackPath := newFlags("clients", "clients [-f stack.yaml] [-url URL] [-o guide.md]", stderr)
	url := flags.String("url", "http://"+service.DefaultListen, "the address clients reach llama-swap at")
	output := flags.String("o", "-", "where to write the guide; - writes it to standard output")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return usageError{fmt.Errorf("clients takes no arguments")}
	}
	if !strings.HasPrefix(*url, "http://") && !strings.HasPrefix(*url, "https://") {
		return usageError{fmt.Errorf("-url %q: give it as http://host:port", *url)}
	}
	st, err := load(*stackPath, stderr)
	if err != nil {
		return err
	}
	store, err := gufo.ReadStore(st.Gufo.ModelsDir)
	if err != nil {
		return err
	}
	if st, err = installedOnly(st, store, stderr); err != nil {
		return err
	}
	guide := clients.Guide(st, *url)
	if *output == "-" {
		_, err := io.WriteString(stdout, guide)
		return err
	}
	if err := writeAtomically(*output, []byte(guide)); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "Wrote %s: %d models.\n", *output, len(st.Models))
	return nil
}

// findLlamaSwap looks for llama-swap on PATH, then next to this executable.
func findLlamaSwap() string {
	if path, err := exec.LookPath("llama-swap"); err == nil {
		return path
	}
	if self, err := os.Executable(); err == nil {
		path := filepath.Join(filepath.Dir(self), "llama-swap")
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

// lingering reports whether systemd keeps this user's manager running
// without a session, so user units start at boot.
func lingering() bool {
	name := os.Getenv("USER")
	if name == "" {
		return false
	}
	_, err := os.Stat(filepath.Join("/var/lib/systemd/linger", name))
	return err == nil
}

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
