package appcmds

import (
	"slices"
	"testing"

	"github.com/shirou/gopsutil/v4/disk"
)

func TestDiskPaths(t *testing.T) {
	part := func(device, mountpoint string, opts ...string) disk.PartitionStat {
		return disk.PartitionStat{Device: device, Mountpoint: mountpoint, Opts: opts}
	}
	tests := []struct {
		name, goos string
		partitions []disk.PartitionStat
		want       []string
	}{
		{"linux hides container, boot, and image mounts", "linux", []disk.PartitionStat{
			part("/dev/sdb1", "/mnt/data", "rw"),
			part("/dev/sda2", "/", "rw"),
			part("/dev/sda1", "/boot/efi", "rw"),
			part("/dev/sdc1", "/var/lib/docker", "rw"),
			part("/dev/sdd1", "/var/lib/docker/volumes/db/_data", "rw"),
			part("/dev/sde1", "/var/lib/kubelet/pods/x/volumes/y", "rw"),
			part("/dev/loop0", "/snap/core/1", "ro"),
		}, []string{"/", "/mnt/data", "/var/lib/docker"}},
		{"one row for each device", "linux", []disk.PartitionStat{
			part("/dev/sda2", "/home", "rw"),
			part("/dev/sda2", "/", "rw"),
			part("/dev/sdb1", "/srv/b", "rw"),
			part("/dev/sdb1", "/srv/a", "rw"),
		}, []string{"/", "/srv/a"}},
		{"root shows in a container", "linux", nil, []string{"/"}},
		{"macOS hides system volumes and network shares", "darwin", []disk.PartitionStat{
			part("/dev/disk3s1s1", "/", "ro", "local"),
			part("/dev/disk3s5", "/System/Volumes/Data", "rw", "nobrowse", "local"),
			part("//nas/share", "/Volumes/share", "rw"),
			part("/dev/disk5s1", "/Volumes/USB", "rw", "local"),
		}, []string{"/", "/Volumes/USB"}},
		{"windows drives", "windows", []disk.PartitionStat{
			part("D:", "D:", "rw"), part("C:", "C:", "rw"),
		}, []string{"C:", "D:"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := diskPaths(tt.goos, tt.partitions); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
