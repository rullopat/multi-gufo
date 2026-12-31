// Package measure loads a stack's models one at a time and measures what
// each takes on this machine: memory, GPU hardware queues and load time.
package measure

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// KFD queue types, as /sys/class/kfd/kfd/proc/<pid>/queues/<id>/type gives
// them (the kernel's enum kfd_queue_type).
const (
	queueCompute = 0
	queueSDMA    = 1
)

// Host reads the memory and GPU counters of a machine with an AMD GPU.
type Host struct {
	// Root is where sys and proc are found: "/" on the machine, a recorded
	// tree in tests.
	Root string
}

// Reading is the machine's state at one moment.
type Reading struct {
	// GTT and VRAM are the AMD GPU's memory in use, in bytes.
	GTT, VRAM uint64
	// MemAvailable is the kernel's estimate of memory free for new work.
	MemAvailable uint64
	// Procs are the processes holding the GPU, by PID.
	Procs []GPUProc
}

// GPUProc is one process holding the GPU, as KFD lists it.
type GPUProc struct {
	PID int
	// ComputeQueues and SDMAQueues are its hardware queues by kind.
	ComputeQueues, SDMAQueues int
	// VRAM is the GPU memory KFD counts for it, in bytes.
	VRAM uint64
	// MappedFile is the part of its files mapped and in memory, in bytes:
	// the weights, while a server that maps them loads.
	MappedFile uint64
}

// GPU is GTT plus VRAM in use.
func (r Reading) GPU() uint64 { return r.GTT + r.VRAM }

// ComputeQueues is every GPU process's compute queues together.
func (r Reading) ComputeQueues() int {
	n := 0
	for _, p := range r.Procs {
		n += p.ComputeQueues
	}
	return n
}

// ProcVRAM is the GPU memory KFD counts for every process together.
func (r Reading) ProcVRAM() uint64 {
	var n uint64
	for _, p := range r.Procs {
		n += p.VRAM
	}
	return n
}

// MappedFile is the mapped files in memory of every GPU process together.
func (r Reading) MappedFile() uint64 {
	var n uint64
	for _, p := range r.Procs {
		n += p.MappedFile
	}
	return n
}

// Read takes a reading.
func (h Host) Read() (Reading, error) {
	var r Reading
	card, err := h.card()
	if err != nil {
		return r, err
	}
	if r.GTT, err = readUint(filepath.Join(card, "mem_info_gtt_used")); err != nil {
		return r, err
	}
	if r.VRAM, err = readUint(filepath.Join(card, "mem_info_vram_used")); err != nil {
		return r, err
	}
	if r.MemAvailable, err = h.memAvailable(); err != nil {
		return r, err
	}
	r.Procs, err = h.gpuProcs()
	return r, err
}

// Busy is how busy the GPU is now, in percent.
func (h Host) Busy() (int, error) {
	card, err := h.card()
	if err != nil {
		return 0, err
	}
	n, err := readUint(filepath.Join(card, "gpu_busy_percent"))
	return int(n), err
}

// card is the device directory of the first AMD GPU with memory counters.
func (h Host) card() (string, error) {
	devices, _ := filepath.Glob(filepath.Join(h.Root, "sys/class/drm/card*/device"))
	sort.Strings(devices)
	for _, dev := range devices {
		vendor, err := os.ReadFile(filepath.Join(dev, "vendor"))
		if err != nil || strings.TrimSpace(string(vendor)) != "0x1002" {
			continue
		}
		if _, err := os.Stat(filepath.Join(dev, "mem_info_gtt_used")); err == nil {
			return dev, nil
		}
	}
	return "", errors.New("no AMD GPU with memory counters in /sys/class/drm")
}

func (h Host) memAvailable() (uint64, error) {
	return readKiB(filepath.Join(h.Root, "proc/meminfo"), "MemAvailable")
}

// readKiB returns, in bytes, the field of a file of "Name:  123 kB" lines,
// as /proc/meminfo and /proc/<pid>/status are.
func readKiB(path, field string) (uint64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && fields[0] == field+":" {
			kib, err := strconv.ParseUint(fields[1], 10, 64)
			if err != nil {
				return 0, fmt.Errorf("%s: %w", field, err)
			}
			return kib * 1024, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}
	return 0, fmt.Errorf("no %s in %s", field, path)
}

// gpuProcs lists the processes KFD knows, with their queues and memory. A
// process that ends while it is read is left out.
func (h Host) gpuProcs() ([]GPUProc, error) {
	dirs, err := os.ReadDir(filepath.Join(h.Root, "sys/class/kfd/kfd/proc"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var procs []GPUProc
	for _, dir := range dirs {
		pid, err := strconv.Atoi(dir.Name())
		if err != nil {
			continue
		}
		base := filepath.Join(h.Root, "sys/class/kfd/kfd/proc", dir.Name())
		p := GPUProc{PID: pid}
		types, _ := filepath.Glob(filepath.Join(base, "queues/*/type"))
		for _, file := range types {
			kind, err := readUint(file)
			if err != nil {
				continue
			}
			switch kind {
			case queueCompute:
				p.ComputeQueues++
			case queueSDMA:
				p.SDMAQueues++
			}
		}
		vrams, _ := filepath.Glob(filepath.Join(base, "vram_*"))
		for _, file := range vrams {
			if n, err := readUint(file); err == nil {
				p.VRAM += n
			}
		}
		if n, err := readKiB(filepath.Join(h.Root, "proc", dir.Name(), "status"), "RssFile"); err == nil {
			p.MappedFile = n
		}
		procs = append(procs, p)
	}
	sort.Slice(procs, func(i, j int) bool { return procs[i].PID < procs[j].PID })
	return procs, nil
}

func readUint(path string) (uint64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", path, err)
	}
	return n, nil
}
