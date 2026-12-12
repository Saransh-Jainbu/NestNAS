package server

import (
	"strconv"
	"strings"
)

func parseMacCPU(out string) (float64, bool) {
	var latest string
	samples := 0
	for _, line := range strings.Split(out, "\n") {
		if fields, ok := strings.CutPrefix(strings.TrimSpace(line), "CPU usage:"); ok {
			latest = fields
			samples++
		}
	}
	if samples < 2 {
		return 0, false
	}
	fields := strings.Fields(latest)
	if len(fields) < 2 || fields[len(fields)-1] != "idle" {
		return 0, false
	}
	idleText, ok := strings.CutSuffix(fields[len(fields)-2], "%")
	if !ok {
		return 0, false
	}
	idle, err := strconv.ParseFloat(idleText, 64)
	if err != nil || !(idle >= 0 && idle <= 100) {
		return 0, false
	}
	return 100 - idle, true
}

func parseMacMemory(total uint64, out string) (uint64, uint64, bool) {
	var pageSize, free, inactive uint64
	var hasFree, hasInactive bool
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if _, size, ok := strings.Cut(line, "page size of "); ok {
			size, _, ok = strings.Cut(size, " bytes")
			if ok {
				pageSize, _ = strconv.ParseUint(size, 10, 64)
			}
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok || (key != "Pages free" && key != "Pages inactive") {
			continue
		}
		count, err := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(value), "."), 10, 64)
		if err != nil {
			return 0, 0, false
		}
		if key == "Pages free" {
			free, hasFree = count, true
		} else {
			inactive, hasInactive = count, true
		}
	}
	if pageSize == 0 || !hasFree || !hasInactive {
		return 0, 0, false
	}
	maxPages := total / pageSize
	if free > maxPages || inactive > maxPages-free {
		return 0, 0, false
	}
	// Free plus inactive pages are an estimate of available memory, not memory pressure.
	return total, (free + inactive) * pageSize, true
}

func parseMacBattery(out string) (batteryInfo, bool) {
	lines := strings.Split(out, "\n")
	var onAC bool
	switch strings.TrimSpace(lines[0]) {
	case "Now drawing from 'AC Power'":
		onAC = true
	case "Now drawing from 'Battery Power'":
	default:
		return batteryInfo{}, false
	}
	for _, line := range lines[1:] {
		if !strings.HasPrefix(strings.TrimSpace(line), "-InternalBattery-") {
			continue
		}
		if strings.Contains(line, "present: false") {
			return batteryInfo{}, false
		}
		level, rest, ok := strings.Cut(line, ";")
		fields := strings.Fields(level)
		if !ok || len(fields) == 0 {
			return batteryInfo{}, false
		}
		percentage, ok := strings.CutSuffix(fields[len(fields)-1], "%")
		percent, err := strconv.Atoi(percentage)
		status, _, _ := strings.Cut(rest, ";")
		if !ok || err != nil || percent < 0 || percent > 100 || strings.TrimSpace(status) == "" {
			return batteryInfo{}, false
		}
		return batteryInfo{Present: true, Percent: percent, Status: strings.TrimSpace(status), OnAC: onAC}, true
	}
	return batteryInfo{}, false
}
