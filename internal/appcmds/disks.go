package appcmds

import (
	"context"
	"runtime"
	"slices"
	"strings"

	"github.com/shirou/gopsutil/v4/disk"
)

// DiskUsage is the usage of one mounted filesystem.
type DiskUsage struct {
	Path  string `json:"path"`
	Used  uint64 `json:"used"`
	Total uint64 `json:"total"`
}

// containerDirs hold mounts that container tools make, for example Docker
// volumes. A disk mounted on one of these directories itself is a real disk.
var containerDirs = []string{
	"/var/lib/docker/",
	"/var/lib/containerd/",
	"/var/lib/containers/",
	"/var/lib/kubelet/",
}

// diskUsages reads the real mounted filesystems. It skips the ones it cannot read.
func diskUsages(ctx context.Context) []DiskUsage {
	// On Windows this can return an error for one drive together with the others.
	// all=false drops bind mounts, overlays, and virtual filesystems on Linux.
	partitions, _ := disk.PartitionsWithContext(ctx, false)
	paths := diskPaths(runtime.GOOS, partitions)

	// A tmpfs /tmp is not a disk, but builds and tests fail when it is full.
	if runtime.GOOS == "linux" && !slices.Contains(paths, "/tmp") {
		if usage, err := disk.UsageWithContext(ctx, "/tmp"); err == nil && usage.Fstype == "tmpfs" {
			paths = append(paths, "/tmp")
		}
	}

	disks := []DiskUsage{}
	for _, path := range paths {
		usage, err := disk.UsageWithContext(ctx, path)
		if err != nil || usage.Total == 0 {
			continue
		}
		used := usage.Used
		if runtime.GOOS == "darwin" {
			// APFS volumes share the free space of one disk, and "/" holds only
			// the system files. Count all that is not free.
			used = usage.Total - usage.Free
		}
		disks = append(disks, DiskUsage{Path: path, Used: used, Total: usage.Total})
	}
	return disks
}

// diskPaths selects the mount points to show, sorted, one for each device.
func diskPaths(goos string, partitions []disk.PartitionStat) []string {
	partitions = slices.Clone(partitions)
	slices.SortFunc(partitions, func(a, b disk.PartitionStat) int {
		return strings.Compare(a.Mountpoint, b.Mountpoint)
	})
	paths := []string{}
	if goos != "windows" {
		// Always show the root: in a container it is an overlay, not a partition.
		paths = append(paths, "/")
	}
	seen := map[string]bool{}
	for _, p := range partitions {
		if p.Mountpoint == "/" {
			seen[p.Device] = true
			continue
		}
		if seen[p.Device] || !isUserDisk(goos, p) {
			continue
		}
		seen[p.Device] = true
		paths = append(paths, p.Mountpoint)
	}
	return paths
}

func isUserDisk(goos string, p disk.PartitionStat) bool {
	// Read-only mounts are images: snaps, ISO files, installers.
	if slices.Contains(p.Opts, "ro") {
		return false
	}
	if goos == "darwin" {
		// nobrowse: system volumes that Finder hides. Not local: network shares.
		return slices.Contains(p.Opts, "local") && !slices.Contains(p.Opts, "nobrowse")
	}
	if p.Mountpoint == "/boot" || strings.HasPrefix(p.Mountpoint, "/boot/") {
		return false
	}
	return !slices.ContainsFunc(containerDirs, func(dir string) bool {
		return strings.HasPrefix(p.Mountpoint, dir)
	})
}
