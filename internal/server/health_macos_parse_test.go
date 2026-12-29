package server

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestParseMacCPU(t *testing.T) {
	first := "CPU usage: 0.0% user, 0.0% sys, 100.0% idle\n"
	for _, tt := range []struct {
		name, output string
		busy         float64
		ok           bool
	}{
		{"second sample", first + "CPU usage: 12.0% user, 13.0% sys, 75.0% idle", 25, true},
		{"idle", first + first, 0, true},
		{"only initial sample", first, 0, false},
		{"malformed latest sample", first + "CPU usage: NaN% idle", 0, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			busy, ok := parseMacCPU(tt.output)
			if busy != tt.busy || ok != tt.ok {
				t.Fatalf("parseMacCPU = %v, %v; want %v, %v", busy, ok, tt.busy, tt.ok)
			}
		})
	}
}

func TestParseMacMemory(t *testing.T) {
	for _, size := range []uint64{4096, 16384} {
		header := "Mach Virtual Memory Statistics: (page size of 4096 bytes)\n"
		if size == 16384 {
			header = "Mach Virtual Memory Statistics: (page size of 16384 bytes)\n"
		}
		total, available, ok := parseMacMemory(256*size, header+"Pages free: 1.\nPages inactive: 2.\nAnonymous pages: 80.\nPages wired down: 24.\nPages stored in compressor: 100.\nPages occupied by compressor: 8.\n")
		if !ok || total != 256*size || available != 144*size {
			t.Fatalf("page size %d: total=%d available=%d ok=%v", size, total, available, ok)
		}
	}
	for _, output := range []string{
		"Pages free: 15.\n",
		"page size of 4096 bytes\nPages free: 15.\n",
		"page size of 4096 bytes\nAnonymous pages: 200.\nPages wired down: 50.\nPages occupied by compressor: 7.",
		"page size of 4096 bytes\nAnonymous pages: 18446744073709551615.\nPages wired down: 0.\nPages occupied by compressor: 0.",
		"page size of 4096 bytes\nAnonymous pages: bad.\nPages wired down: 1.\nPages occupied by compressor: 0.",
		"page size of 4096 bytes\nAnonymous pages: 5.\nPages wired down: 1.",
	} {
		if _, _, ok := parseMacMemory(256*4096, output); ok {
			t.Fatalf("accepted incomplete or invalid memory output %q", output)
		}
	}
}

func TestParseMacBattery(t *testing.T) {
	for _, tt := range []struct {
		name, output string
		want         batteryInfo
	}{
		{"charging", "Now drawing from 'AC Power'\n -InternalBattery-0 (id=123)\t73%; charging; 1:20 remaining present: true",
			batteryInfo{Present: true, Percent: 73, Status: "charging", OnAC: true}},
		{"discharging", "Now drawing from 'Battery Power'\n -InternalBattery-0 (id=123)\t42%; discharging; 2:50 remaining present: true",
			batteryInfo{Present: true, Percent: 42, Status: "discharging"}},
		{"desktop", "Now drawing from 'AC Power'\n", batteryInfo{}},
		{"UPS is not laptop battery", "Now drawing from 'AC Power'\n -UPS-0 100%; charged;", batteryInfo{}},
		{"unavailable percentage", "Now drawing from 'Battery Power'\n -InternalBattery-0 unknown; discharging;", batteryInfo{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseMacBattery(tt.output)
			if got != tt.want || ok != tt.want.Present {
				t.Fatalf("parseMacBattery = %+v, %v; want %+v", got, ok, tt.want)
			}
		})
	}
}

func TestAvgCPUUnavailable(t *testing.T) {
	zero, busy := 0.0, 40.0
	if got := avgCPU([]monSample{{}, {CPU: &zero}, {CPU: &busy}}); got == nil || *got != 20 {
		t.Fatalf("expected measured 0%% to count and missing samples to be ignored; got %v", got)
	}
	if got := avgCPU([]monSample{{CPU: &busy}, {}}); got != nil {
		t.Fatalf("expected missing latest sample to be unavailable; got %v", got)
	}
}

func TestMacCPUOnDemand(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &Server{moving: 1} // Skip storage I/O in the sampler.
		m := &s.mon
		calls := 0
		read := func() (float64, bool) {
			calls++
			time.Sleep(2500 * time.Millisecond)
			return 25, true
		}
		m.requestMacCPU(read)
		synctest.Wait()
		// A slow probe must not hold up network speed history.
		start := time.Now()
		s.sample()
		if len(m.hist) != 1 || !time.Now().Equal(start) {
			t.Fatal("sampling waited for top")
		}
		time.Sleep(2 * time.Second)
		m.requestMacCPU(read)
		synctest.Wait()
		if calls != 1 {
			t.Fatalf("overlapping probes: %d", calls)
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if got := m.macCPU.latest(time.Now()); got == nil || *got != 25 {
			t.Fatalf("reading: %v", got)
		}
		// Even after the probe completes, dashboard refreshes must be throttled.
		m.requestMacCPU(read)
		synctest.Wait()
		if calls != 1 {
			t.Fatal("probe restarted before five-second interval")
		}
		time.Sleep(time.Minute)
		if calls != 1 || m.macCPU.latest(time.Now()) != nil {
			t.Fatal("idle probe ran or kept stale data")
		}
		m.requestMacCPU(func() (float64, bool) { calls++; return 0, false })
		synctest.Wait()
		m.requestMacCPU(read)
		synctest.Wait()
		if calls != 2 || m.macCPU.latest(time.Now()) != nil {
			t.Fatal("failed reading or throttle mishandled")
		}
	})
}
