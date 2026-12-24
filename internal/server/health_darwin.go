package server

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Limit command latency so a busy or sleeping machine cannot stall the sampler.
func macHealthOutput(path string, args ...string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	return string(out), err == nil
}

func osCPU() (uint64, uint64, bool) { return 0, 0, false }

func osCPUPercent() (float64, bool) {
	// Use the second report to measure activity over an actual one-second interval.
	out, ok := macHealthOutput("/usr/bin/top", "-l", "2", "-s", "1", "-n", "0")
	if !ok {
		return 0, false
	}
	return parseMacCPU(out)
}

func osMem() (uint64, uint64, bool) {
	raw, ok := macHealthOutput("/usr/sbin/sysctl", "-n", "hw.memsize")
	if !ok {
		return 0, 0, false
	}
	total, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	if err != nil || total == 0 {
		return 0, 0, false
	}
	out, ok := macHealthOutput("/usr/bin/vm_stat")
	if !ok {
		return 0, 0, false
	}
	return parseMacMemory(total, out)
}

func osBattery() (batteryInfo, bool) {
	out, ok := macHealthOutput("/usr/bin/pmset", "-g", "batt")
	if !ok {
		return batteryInfo{}, false
	}
	return parseMacBattery(out)
}

func osDescribeDrive(path string, d *driveReport) bool {
	var st syscall.Statfs_t
	if syscall.Statfs(path, &st) != nil {
		return false
	}
	const mountReadOnly = 1 // Darwin MNT_RDONLY from sys/mount.h.
	d.ReadOnly = st.Flags&mountReadOnly != 0
	var name strings.Builder
	for _, c := range st.Fstypename {
		if c == 0 {
			break
		}
		name.WriteByte(byte(c))
	}
	d.FS = name.String()
	return true
}

func osRSS() (uint64, bool)                { return 0, false }
func osUptime() (float64, bool)            { return 0, false }
func osDriveDev(_ string) (string, bool)   { return "", false }
func osDiskStat(_ string) (diskStat, bool) { return diskStat{}, false }
