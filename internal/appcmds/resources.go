package appcmds

import (
	"context"
	"os"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

// cpuSampleWindow is how long one request measures CPU load. Each request
// takes its own sample, so several clients do not disturb each other.
const cpuSampleWindow = 300 * time.Millisecond

// SystemResources is the load of the whole machine Jean runs on.
type SystemResources struct {
	CPUPercent  float64 `json:"cpuPercent"` // 0-100 over all cores
	MemoryUsed  uint64  `json:"memoryUsed"`
	MemoryTotal uint64  `json:"memoryTotal"`
	// Disk that holds the home directory, where worktrees are by default.
	// Both are 0 when the disk cannot be read.
	DiskUsed  uint64 `json:"diskUsed"`
	DiskTotal uint64 `json:"diskTotal"`
}

// GetSystemResources samples the machine once. It blocks for cpuSampleWindow.
func GetSystemResources(ctx context.Context) (SystemResources, error) {
	memory, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return SystemResources{}, err
	}
	percent, err := cpu.PercentWithContext(ctx, cpuSampleWindow, false)
	if err != nil {
		return SystemResources{}, err
	}
	res := SystemResources{MemoryUsed: memory.Used, MemoryTotal: memory.Total}
	if len(percent) > 0 {
		res.CPUPercent = percent[0]
	}
	if home, err := os.UserHomeDir(); err == nil {
		if usage, err := disk.UsageWithContext(ctx, home); err == nil {
			res.DiskUsed, res.DiskTotal = usage.Used, usage.Total
		}
	}
	return res, nil
}
