package measure

import (
	"context"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
	"github.com/rullopat/multi-gufo/internal/swapconfig"
)

const gib = 1 << 30

// Headroom is added to a measured need to propose memory_gib, up to
// MaxHeadroomGiB: 10% of a 100 GiB model would keep 10 GiB idle.
const (
	Headroom       = 0.10
	MaxHeadroomGiB = 4
)

// Result is what one model took.
type Result struct {
	Name string
	// Load is the time from start to /ready.
	Load time.Duration
	// PeakGPU is the most GTT plus VRAM in use above the reading before it
	// started; PeakMemDrop the most MemAvailable fell; PeakProcVRAM the most
	// GPU memory KFD counted for its process. Bytes.
	PeakGPU, PeakMemDrop, PeakProcVRAM uint64
	// PeakWithFile is the most GTT, VRAM and mapped files took at one moment.
	// Some servers keep the whole file of weights mapped while they copy it
	// to the GPU and need both to finish loading, but MemAvailable counts the
	// mapped pages as free. Bytes.
	PeakWithFile uint64
	// Outstanding is prompt state a text server reserved at load but hasn't
	// backed with memory yet: it fills as conversations grow, so the peak
	// of a short request misses it. Bytes, from Gufo's load_completed log.
	Outstanding uint64
	// Queues is the most compute queues it held.
	Queues int
	// Note says what was left out, such as the request.
	Note string
	Err  error
}

// Held is what the model holds once loaded: the larger of the two memory
// measures, GTT and VRAM missing what the process holds in ordinary RAM and
// MemAvailable missing mapped weights, plus the prompt state still to fill.
func (r Result) Held() uint64 {
	return max(r.PeakGPU, r.PeakMemDrop) + r.Outstanding
}

// Peak is the most the model needs at any moment: what it holds, or what it
// took to load when that is more.
func (r Result) Peak() uint64 {
	return max(r.Held(), r.PeakWithFile)
}

var outstandingPattern = regexp.MustCompile(`event=load_completed\b.*\bstate_outstanding_mib=(\d+)`)

// outstanding reads state_outstanding_mib from the load_completed line Gufo's
// text servers log, in bytes; 0 without one.
func outstanding(log []byte) uint64 {
	m := outstandingPattern.FindSubmatch(log)
	if m == nil {
		return 0
	}
	mib, _ := strconv.ParseUint(string(m[1]), 10, 64)
	return mib << 20
}

// Propose returns memory_gib and gpu_queues for a model from its result: what
// it holds plus the RAM cache it may still grow into, or what it took to load
// when that is more, plus Headroom (at most MaxHeadroomGiB), rounded up to a
// whole GiB; and the queues it held, or its current gpu_queues when none were
// seen.
func Propose(r Result, m stack.Model) (memoryGiB float64, queues int) {
	need := float64(r.Held()) / gib
	if m.Cache != nil {
		need += m.Cache.RAMGiB
	}
	need = max(need, float64(r.PeakWithFile)/gib)
	memoryGiB = math.Ceil(need + min(need*Headroom, MaxHeadroomGiB))
	queues = r.Queues
	if queues == 0 {
		queues = m.GPUQueues
	}
	return memoryGiB, queues
}

// Options control a run.
type Options struct {
	Host Host
	// LoadOnly sends no request.
	LoadOnly bool
	// Progress gets a line per step.
	Progress io.Writer
	// Interval is how often memory is read.
	Interval time.Duration
	// Settle is how long a loaded set is left idle before, and while, the
	// GPU's busy level is read (RunSets).
	Settle time.Duration
}

// Run measures the named models, or every model, one at a time. It refuses
// to start while another process holds the GPU, since the readings would
// mix. A model that fails is reported in its Result and the run goes on.
func Run(ctx context.Context, st *stack.Stack, store *gufo.Store, names []string, opts Options) ([]Result, error) {
	if len(names) == 0 {
		names = st.ModelNames()
	}
	for _, name := range names {
		if _, ok := st.Models[name]; !ok {
			return nil, fmt.Errorf("not in the stack: %s (it has %s)", name, strings.Join(st.ModelNames(), ", "))
		}
	}
	if opts.Interval == 0 {
		opts.Interval = 250 * time.Millisecond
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
	var results []Result
	for i, name := range names {
		fmt.Fprintf(opts.Progress, "[%d/%d] %s\n", i+1, len(names), name)
		r := measureOne(ctx, st, store, name, opts)
		if r.Err != nil {
			fmt.Fprintf(opts.Progress, "  failed: %v\n", r.Err)
		}
		results = append(results, r)
		if ctx.Err() != nil {
			return results, ctx.Err()
		}
		// The next model must find the GPU as empty as this one did.
		if err := idle(opts.Host, 30*time.Second); err != nil {
			return results, err
		}
	}
	return results, nil
}

// idle waits up to wait for no process to hold the GPU.
func idle(h Host, wait time.Duration) error {
	deadline := time.Now().Add(wait)
	for {
		r, err := h.Read()
		if err != nil {
			return err
		}
		if len(r.Procs) == 0 {
			return nil
		}
		if time.Now().After(deadline) {
			var pids []string
			for _, p := range r.Procs {
				pids = append(pids, strconv.Itoa(p.PID))
			}
			return fmt.Errorf("the GPU is in use by process %s: unload llama-swap's models (curl its /unload) or stop it, then measure again",
				strings.Join(pids, ", "))
		}
		time.Sleep(time.Second)
	}
}

func measureOne(ctx context.Context, st *stack.Stack, store *gufo.Store, name string, opts Options) Result {
	r := Result{Name: name}
	base, err := opts.Host.Read()
	if err != nil {
		r.Err = err
		return r
	}
	sampler := newSampler(opts.Host, base, opts.Interval)
	defer sampler.stop()
	srv, err := startServer(ctx, st, store, name)
	if srv != nil {
		defer srv.stop()
	}
	if err != nil {
		r.Err = err
		return r
	}
	r.Load = srv.load
	r.Outstanding = srv.outstanding
	fmt.Fprintf(opts.Progress, "  ready in %s\n", r.Load.Round(100*time.Millisecond))
	r.Note, r.Err = srv.exercise(ctx, opts.LoadOnly)
	// Let memory freed after the request settle into the last reading.
	time.Sleep(time.Second)
	sampler.stop()
	p := sampler.peaks()
	r.PeakGPU, r.PeakMemDrop, r.PeakProcVRAM, r.PeakWithFile, r.Queues = p.gpu, p.memDrop, p.procVRAM, p.withFile, p.queues
	return r
}

// server is one model's Gufo server, started as llama-swap would start it.
type server struct {
	name  string
	serve string
	// picturesOnly is a text model that reads pictures and no text.
	picturesOnly bool
	cmd          gufo.Command
	proc         *exec.Cmd
	exited       chan error
	url          string
	logPath      string
	logFile      *os.File
	// load is the time from start to /ready; outstanding the prompt state
	// it announced, in bytes.
	load        time.Duration
	outstanding uint64
}

// startServer starts the model's server on a free port, writing its output
// to measure.log in its data directory, and waits until it is ready. On an
// error after the start, the returned server must still be stopped.
func startServer(ctx context.Context, st *stack.Stack, store *gufo.Store, name string) (*server, error) {
	cmd, err := swapconfig.ServeCommand(st, store, name)
	if err != nil {
		return nil, err
	}
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	s := &server{name: name, serve: st.Models[name].Serve, picturesOnly: picturesOnly(st.Models[name]),
		cmd: cmd, url: "http://127.0.0.1:" + strconv.Itoa(port),
		logPath: filepath.Join(gufo.NewRuntime(st.Gufo).HostDataDir(name), "measure.log")}
	if s.logFile, err = os.Create(s.logPath); err != nil {
		return nil, err
	}
	args := argv(cmd, port)
	s.proc = exec.Command(args[0], args[1:]...)
	s.proc.Env = append(os.Environ(), cmd.Env...)
	s.proc.Stdout, s.proc.Stderr = s.logFile, s.logFile
	start := time.Now()
	if err := s.proc.Start(); err != nil {
		s.logFile.Close()
		return nil, err
	}
	s.exited = make(chan error, 1)
	go func() { s.exited <- s.proc.Wait() }()

	timeout := time.Duration(st.LlamaSwap.HealthCheckTimeout) * time.Second
	if err := waitReady(ctx, s.url, timeout, s.exited); err != nil {
		return s, fmt.Errorf("%w (server output in %s)", err, s.logPath)
	}
	s.load = time.Since(start)
	if log, err := os.ReadFile(s.logPath); err == nil {
		s.outstanding = outstanding(log)
	}
	return s, nil
}

// exercise sends the server its modality's request, unless loadOnly, and
// returns the note to show and the request's error.
func (s *server) exercise(ctx context.Context, loadOnly bool) (string, error) {
	exercise, ok := Exercises[s.serve]
	if s.picturesOnly {
		exercise = exercisePicture
	}
	switch {
	case loadOnly:
		return "loaded only", nil
	case !ok:
		return "no request for serve: " + s.serve + ": loaded only", nil
	}
	client := &http.Client{Timeout: 2 * time.Hour}
	note, err := exercise(ctx, client, s.url)
	if err != nil {
		err = fmt.Errorf("request: %w", err)
	}
	return note, err
}

// picturesOnly reports whether m is a text model whose capabilities say it
// reads pictures and no text, such as one that turns a picture into SVG: it
// refuses the chat request the others get.
func picturesOnly(m stack.Model) bool {
	if m.Serve != "llm" || m.Capabilities == nil || len(m.Capabilities.In) == 0 {
		return false
	}
	return slices.Contains(m.Capabilities.In, "image") && !slices.Contains(m.Capabilities.In, "text")
}

// stop stops the server and closes its log.
func (s *server) stop() {
	stopServer(s.cmd, s.proc, s.exited)
	s.logFile.Close()
}

// argv is the command as one argument list, on a fixed port.
func argv(cmd gufo.Command, port int) []string {
	var args []string
	for _, line := range cmd.Lines {
		for _, arg := range line {
			args = append(args, strings.ReplaceAll(arg, "${PORT}", strconv.Itoa(port)))
		}
	}
	return args
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// waitReady polls /ready until it answers 200, the server exits, or timeout
// passes.
func waitReady(ctx context.Context, url string, timeout time.Duration, exited <-chan error) error {
	client := &http.Client{Timeout: 5 * time.Second}
	deadline := time.Now().Add(timeout)
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/ready", nil)
		if err != nil {
			return err
		}
		if resp, err := client.Do(req); err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case err := <-exited:
			return fmt.Errorf("the server exited before it was ready: %v", err)
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("not ready after %s", timeout)
		}
	}
}

// stopServer stops the server as llama-swap would, then makes sure the
// process is gone.
func stopServer(cmd gufo.Command, proc *exec.Cmd, exited <-chan error) {
	if cmd.Stop != nil {
		_ = exec.Command(cmd.Stop[0], cmd.Stop[1:]...).Run()
	} else {
		_ = proc.Process.Signal(syscall.SIGTERM)
	}
	select {
	case <-exited:
	case <-time.After(30 * time.Second):
		_ = proc.Process.Kill()
		<-exited
	}
}

// sampler reads the host until stopped and keeps the peaks.
type sampler struct {
	host Host
	base Reading
	done chan struct{}
	once sync.Once
	wg   sync.WaitGroup

	mu   sync.Mutex
	peak peaks
}

// peaks are the most each reading showed above the baseline, in bytes.
type peaks struct {
	gpu, memDrop, procVRAM, withFile uint64
	queues                           int
}

func newSampler(h Host, base Reading, every time.Duration) *sampler {
	s := &sampler{host: h, base: base, done: make(chan struct{})}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		for {
			s.sample()
			select {
			case <-s.done:
				return
			case <-ticker.C:
			}
		}
	}()
	return s
}

func (s *sampler) sample() {
	r, err := s.host.Read()
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.add(r)
}

// add takes a reading into the peaks; the caller holds mu.
func (s *sampler) add(r Reading) {
	if gpu := r.GPU(); gpu > s.base.GPU() {
		s.peak.gpu = max(s.peak.gpu, gpu-s.base.GPU())
		s.peak.withFile = max(s.peak.withFile, gpu-s.base.GPU()+r.MappedFile())
	}
	if r.MemAvailable < s.base.MemAvailable {
		s.peak.memDrop = max(s.peak.memDrop, s.base.MemAvailable-r.MemAvailable)
	}
	s.peak.procVRAM = max(s.peak.procVRAM, r.ProcVRAM())
	s.peak.queues = max(s.peak.queues, r.ComputeQueues())
}

func (s *sampler) stop() {
	s.once.Do(func() { close(s.done) })
	s.wg.Wait()
}

func (s *sampler) peaks() peaks {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.peak
}
