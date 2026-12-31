package measure

import (
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
	"github.com/rullopat/multi-gufo/internal/swapconfig"
)

// BusyIdlePercent is how busy the GPU may stay with every model in a set
// loaded and idle: past 8 hardware compute queues it stays at 100% (MG-002).
const BusyIdlePercent = 50

// warningPattern matches what Gufo logs when the models beside it leave it
// short: more queues than its budget, a prompt cache it couldn't take, or
// memory the cache had to give back.
var warningPattern = regexp.MustCompile(`event=(queue_budget_exceeded|ram_cache_refused|host_pressure_release|state_reclaim_failed)\b`)

// SetResult is what a set of models took, loaded together.
type SetResult struct {
	Models []string
	// DeclaredMiB is the set's summed memory_gib, as llama-swap counts it.
	DeclaredMiB int
	// PeakGPU and PeakMemDrop are as in Result, for the whole set; Outstanding
	// is the prompt state its text models announced but haven't backed.
	PeakGPU, PeakMemDrop, Outstanding uint64
	// PeakWithFile is as in Result: for a set, the models already loaded and
	// the one loading with its file.
	PeakWithFile uint64
	// Queues is the most compute queues the set held.
	Queues int
	// BusyIdle is the GPU's busy level with the set loaded and idle, in
	// percent; -1 when the GPU doesn't report it.
	BusyIdle int
	// Warnings are Gufo's warnings, as model: event.
	Warnings []string
	// Notes are the requests' notes, as model: note.
	Notes []string
	Err   error
}

// Peak is what the set took at most: loaded, with the prompt state still to
// fill, or while one of its models was loading.
func (r SetResult) Peak() uint64 {
	return max(max(r.PeakGPU, r.PeakMemDrop)+r.Outstanding, r.PeakWithFile)
}

// Problems are why the set may not fit: a failure, more memory or queues
// than the machine's pools, the GPU busy at idle, or Gufo's warnings.
func (r SetResult) Problems(st *stack.Stack) []string {
	var problems []string
	if r.Err != nil {
		problems = append(problems, r.Err.Error())
	}
	if pool := uint64(swapconfig.Pools(st)[swapconfig.PoolMemory]) << 20; r.Peak() > pool {
		problems = append(problems, fmt.Sprintf("took %.1f GiB, over the %g GiB that may be loaded", float64(r.Peak())/gib, st.Machine.MemoryGiB))
	}
	if r.Queues > st.Machine.GPUQueues {
		problems = append(problems, fmt.Sprintf("held %d GPU queues, over the %d that may be", r.Queues, st.Machine.GPUQueues))
	}
	if r.BusyIdle >= BusyIdlePercent {
		problems = append(problems, fmt.Sprintf("the GPU stayed %d%% busy at idle", r.BusyIdle))
	}
	return append(problems, r.Warnings...)
}

// RunSets loads each set's models together, one after another as llama-swap
// would, sends each its request, then reads how busy the GPU stays at idle,
// and stops them before the next set. Like Run, it starts only on an idle
// GPU, and a set that fails is reported in its SetResult.
func RunSets(ctx context.Context, st *stack.Stack, store *gufo.Store, sets [][]string, opts Options) ([]SetResult, error) {
	for _, set := range sets {
		for _, name := range set {
			if _, ok := st.Models[name]; !ok {
				return nil, fmt.Errorf("not in the stack: %s", name)
			}
		}
	}
	if opts.Interval == 0 {
		opts.Interval = 250 * time.Millisecond
	}
	if opts.Settle == 0 {
		opts.Settle = 10 * time.Second
	}
	if opts.Progress == nil {
		opts.Progress = io.Discard
	}
	if err := idle(opts.Host, 0); err != nil {
		return nil, err
	}
	for _, dir := range swapconfig.DataDirs(st) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	var results []SetResult
	for i, set := range sets {
		fmt.Fprintf(opts.Progress, "[%d/%d] %s\n", i+1, len(sets), strings.Join(set, ", "))
		r := measureSet(ctx, st, store, set, opts)
		if r.Err != nil {
			fmt.Fprintf(opts.Progress, "  failed: %v\n", r.Err)
		}
		results = append(results, r)
		if ctx.Err() != nil {
			return results, ctx.Err()
		}
		if err := idle(opts.Host, 60*time.Second); err != nil {
			return results, err
		}
	}
	return results, nil
}

func measureSet(ctx context.Context, st *stack.Stack, store *gufo.Store, set []string, opts Options) SetResult {
	r := SetResult{Models: set, BusyIdle: -1}
	for _, name := range set {
		r.DeclaredMiB += swapconfig.Capacities(st.Models[name])[swapconfig.PoolMemory]
	}
	base, err := opts.Host.Read()
	if err != nil {
		r.Err = err
		return r
	}
	sampler := newSampler(opts.Host, base, opts.Interval)
	defer sampler.stop()

	var servers []*server
	defer func() {
		// Stop the last started first, as unloading the set would.
		for _, s := range slices.Backward(servers) {
			s.stop()
		}
	}()
	for _, name := range set {
		s, err := startServer(ctx, st, store, name)
		if s != nil {
			servers = append(servers, s)
		}
		if err != nil {
			r.Err = fmt.Errorf("%s: %w", name, err)
			break
		}
		r.Outstanding += s.outstanding
		fmt.Fprintf(opts.Progress, "  %s ready in %s\n", name, s.load.Round(100*time.Millisecond))
	}
	if r.Err == nil {
		for _, s := range servers {
			note, err := s.exercise(ctx, opts.LoadOnly)
			if note != "" {
				r.Notes = append(r.Notes, s.name+": "+note)
			}
			if err != nil {
				r.Err = fmt.Errorf("%s: %w", s.name, err)
				break
			}
		}
	}
	if r.Err == nil {
		r.BusyIdle = busyAtIdle(ctx, opts.Host, opts.Settle)
	}
	sampler.stop()
	p := sampler.peaks()
	r.PeakGPU, r.PeakMemDrop, r.PeakWithFile, r.Queues = p.gpu, p.memDrop, p.withFile, p.queues
	for _, s := range servers {
		r.Warnings = append(r.Warnings, logWarnings(s.name, s.logPath)...)
	}
	return r
}

// busyAtIdle waits for the GPU to settle after the requests, then returns
// its average busy level over the same time; -1 when it isn't reported.
func busyAtIdle(ctx context.Context, h Host, settle time.Duration) int {
	wait := func(d time.Duration) bool {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(d):
			return true
		}
	}
	if !wait(settle) {
		return -1
	}
	sum, n := 0, 0
	for deadline := time.Now().Add(settle); time.Now().Before(deadline); {
		busy, err := h.Busy()
		if err != nil {
			return -1
		}
		sum += busy
		n++
		if !wait(500 * time.Millisecond) {
			break
		}
	}
	if n == 0 {
		return -1
	}
	return sum / n
}

// logWarnings returns the distinct warnings in a server's log, as name: event.
func logWarnings(name, path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var events []string
	for _, m := range warningPattern.FindAllSubmatch(data, -1) {
		event := name + ": " + string(m[1])
		if !slices.Contains(events, event) {
			events = append(events, event)
		}
	}
	return events
}
