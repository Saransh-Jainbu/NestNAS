//go:build !windows && !darwin

package server

// Linux health readings come from /proc and /sys in health.go.

func osCPU() (busy, total uint64, ok bool)          { return 0, 0, false }
func osMem() (total, avail uint64, ok bool)         { return 0, 0, false }
func osRSS() (uint64, bool)                         { return 0, false }
func osUptime() (float64, bool)                     { return 0, false }
func osBattery() (batteryInfo, bool)                { return batteryInfo{}, false }
func osDriveDev(_ string) (string, bool)            { return "", false }
func osDescribeDrive(_ string, _ *driveReport) bool { return false }
func osDiskStat(_ string) (diskStat, bool)          { return diskStat{}, false }

func osCPUPercent() (float64, bool) { return 0, false }
