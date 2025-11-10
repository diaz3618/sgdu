package diskinfo

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

type DiskInfo struct {
	Device      string
	MountPoint  string
	FSType      string
	Total       uint64
	Used        uint64
	Free        uint64
	UsedPercent float64
}

func GetAllDisks() ([]DiskInfo, error) {
	return GetAllDisksWithFilter(true)
}

func GetAllDisksWithFilter(skipPseudo bool) ([]DiskInfo, error) {
	var disks []DiskInfo

	file, err := os.Open("/proc/mounts")
	if err != nil {
		return nil, fmt.Errorf("failed to open /proc/mounts: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	seenMountPoints := make(map[string]bool)

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		
		if len(fields) < 3 {
			continue
		}

		device := fields[0]
		mountPoint := fields[1]
		fsType := fields[2]

		if skipPseudo && shouldSkipFilesystem(device, fsType, mountPoint) {
			continue
		}

		if seenMountPoints[mountPoint] {
			continue
		}
		seenMountPoints[mountPoint] = true

		info, err := getDiskUsage(mountPoint)
		if err != nil {
			continue
		}

		info.Device = device
		info.MountPoint = mountPoint
		info.FSType = fsType

		disks = append(disks, info)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading /proc/mounts: %w", err)
	}

	return disks, nil
}

func GetDiskUsage(path string) (DiskInfo, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return DiskInfo{}, fmt.Errorf("failed to resolve path: %w", err)
	}

	info, err := getDiskUsage(absPath)
	if err != nil {
		return DiskInfo{}, err
	}

	info.MountPoint = absPath
	return info, nil
}

func getDiskUsage(path string) (DiskInfo, error) {
	var stat unix.Statfs_t
	err := unix.Statfs(path, &stat)
	if err != nil {
		return DiskInfo{}, fmt.Errorf("failed to get disk stats for %s: %w", path, err)
	}

	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bfree * uint64(stat.Bsize)
	avail := stat.Bavail * uint64(stat.Bsize)
	used := total - free

	usedPercent := 0.0
	if total > 0 {
		usedPercent = float64(used) / float64(total) * 100
	}

	return DiskInfo{
		Total:       total,
		Used:        used,
		Free:        avail,
		UsedPercent: usedPercent,
	}, nil
}

func shouldSkipFilesystem(device, fsType, mountPoint string) bool {
	pseudoFS := []string{
		"proc", "sysfs", "devpts", "tmpfs", "devtmpfs",
		"cgroup", "cgroup2", "pstore", "bpf", "tracefs",
		"debugfs", "hugetlbfs", "mqueue", "configfs",
		"fusectl", "securityfs", "selinuxfs", "systemd-1",
		"efivarfs", "autofs", "rpc_pipefs", "overlay",
	}

	for _, pfs := range pseudoFS {
		if fsType == pfs {
			return true
		}
	}

	if !strings.HasPrefix(device, "/") {
		return true
	}

	if strings.HasPrefix(device, "/dev/loop") {
		return true
	}

	skipMounts := []string{
		"/proc", "/sys", "/dev", "/run", "/boot/efi",
	}

	for _, skip := range skipMounts {
		if strings.HasPrefix(mountPoint, skip) {
			return true
		}
	}

	return false
}

func GetRootDisk() (DiskInfo, error) {
	return GetDiskUsage("/")
}

func IsReadable(path string) bool {
	return unix.Access(path, unix.R_OK) == nil
}
