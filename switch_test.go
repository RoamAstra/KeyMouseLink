package main

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

type scripted struct {
	simulation
	reads []int
	fail  bool
}

func (h *scripted) Read(context.Context, string) (int, error) {
	if len(h.reads) == 0 {
		return 0, errUnknown
	}
	n := h.reads[0]
	h.reads = h.reads[1:]
	if n < 0 {
		return 17, errors.New("transient error")
	}
	return n, nil
}
func (h *scripted) Write(ctx context.Context, key string, n int) error {
	if err := h.simulation.Write(ctx, key, n); err != nil {
		return err
	}
	if h.fail {
		return errUnknown
	}
	return nil
}
func TestSwitch(t *testing.T) {
	for _, tc := range []struct {
		name   string
		reads  []int
		fail   bool
		writes int
		status string
	}{
		{"already", []int{15}, false, 0, "already"},
		{"synchronizing before read", []int{-1, 0, 17, 15, 15}, false, 1, "confirmed"},
		{"return delayed change", []int{15, 17, 17, 15, 15}, false, 1, "confirmed"},
		{"return unstable", []int{15, 17, -1}, false, 0, "uncertain"},
		{"return stable", []int{15, 15}, false, 0, "already"},
		{"return stable after timeout", []int{15, -1, -1, 15}, false, 0, "already"},
		{"unknown", []int{-1}, false, 0, "unreadable"},
		{"invalid", []int{256}, false, 0, "unreadable"},
		{"sync", []int{17, -1, -1, 0, 15, 15}, false, 1, "confirmed"},
		{"no reply", []int{17}, false, 1, "uncertain"},
		{"unstable", []int{17, 17, -1, 17, 16, 17, 15}, false, 1, "uncertain"},
		{"late rollback", []int{17, 15, 17, 17, 15, 15}, false, 2, "confirmed"},
		{"limit", []int{17, 17, 17, 17, 17, 17, 17}, false, 2, "mismatch"},
		{"write may have reached panel", []int{17, 15, 15}, true, 1, "confirmed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &scripted{reads: tc.reads, fail: tc.fail}
			status := ""
			var delays []time.Duration
			switchInput(context.Background(), h, "panel", 15, strings.HasPrefix(tc.name, "return "), func(_ context.Context, d time.Duration) bool { delays = append(delays, d); return true }, func(s string, _ int) { status = s })
			if status != tc.status || len(h.writes) != tc.writes {
				t.Fatalf("%q writes %v", status, h.writes)
			}
			if status == "confirmed" && delays[len(delays)-1] < 3*time.Second {
				t.Fatal("no late check")
			}
			for _, n := range h.writes {
				if n != 15 {
					t.Fatal(n)
				}
			}
		})
	}
}

func TestCancelled(t *testing.T) {
	for _, when := range []string{"reading", "writing", "verifying", "retry"} {
		ctx, cancel := context.WithCancel(context.Background())
		h := &scripted{reads: []int{17, 17, 17, 17, 17}}
		switchInput(ctx, h, "panel", 15, false, func(context.Context, time.Duration) bool { return true }, func(s string, _ int) {
			if s == when {
				cancel()
			}
		})
		cancel()
		want := 1
		if when == "reading" || when == "writing" {
			want = 0
		}
		if len(h.writes) != want {
			t.Fatal(when, h.writes)
		}
	}
}

func TestLearning(t *testing.T) {
	original := []Device{{ID: "a", Name: "a"}, {ID: "b", Name: "b"}, {ID: "c", Name: "c"}}
	other := []Device{{ID: "c", Name: "c"}, {ID: "d", Name: "d"}}
	now := time.Now()
	l := newLesson(original, now)
	see := func(ds []Device, n int) string {
		var phase string
		for i := 0; i < n; i++ {
			now = now.Add(interval)
			phase, _ = l.observe(ds, now)
		}
		return phase
	}
	if see(other, 4) != "away" || see(original, 2) != "away" || see(other, 5) != "back" || see(original, 3) != "settling" {
		t.Fatal("bad debounce")
	}
	phase, ds := l.observe(original, now.Add(2*time.Second))
	if phase != "choose" || !reflect.DeepEqual(ds, original[:2]) {
		t.Fatalf("%s %+v", phase, ds)
	}
	if see(original, 1) == "back" {
		t.Fatal()
	}
	phase, _ = l.observe(nil, l.until)
	if phase != "timeout" {
		t.Fatal(phase)
	}
}

func TestEdges(t *testing.T) {
	var edge edge
	var at []int
	for i, s := range "11100001100000110111" {
		if edge.observe(s == '1') {
			at = append(at, i)
		}
	}
	if !reflect.DeepEqual(at, []int{13, 19}) {
		t.Fatal(at)
	}
}
