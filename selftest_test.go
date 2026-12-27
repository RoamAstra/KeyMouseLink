package main

import (
	"context"
	"testing"
	"time"
)

func checkRig(t *testing.T, reads ...int) (*Controller, *scripted) {
	t.Helper()
	a, _ := fixture(t)
	h := &scripted{reads: reads}
	h.present = true
	a.hw = h
	a.delay = func(ctx context.Context, d time.Duration) bool { return ctx.Err() == nil }
	must(t, a, "beginCheck")
	return a, h
}

func settled(t *testing.T, a *Controller) RoundTrip {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		a.Lock()
		busy, result := a.Busy, *a.Check
		a.Unlock()
		if !busy {
			return result
		}
		if time.Now().After(deadline) {
			t.Fatal("request did not settle")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestEvidence(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		reads                   []int
		out, back, screen, menu string
		fail                    bool
		count                   int
		expected                string
	}{
		{"full proof", []int{17, 15, 15, 15, 17, 17}, "confirmed", "confirmed", "yes", "no", false, 2, "observed"},
		{"menu recovery", []int{17, 15, 15, 15, 17, 17}, "confirmed", "confirmed", "yes", "yes", false, 2, "unproven"},
		{"DP selected but black", []int{17, 15, 15, 15, 17, 17}, "confirmed", "confirmed", "no", "no", false, 2, "unproven"},
		{"unknown desktop", []int{17, 15, 15, 15, 17, 17}, "confirmed", "confirmed", "unsure", "no", false, 2, "unproven"},
		{"auto return", []int{17, 15, 15, 17, 17}, "confirmed", "already", "yes", "no", false, 1, "unproven"},
		{"inactive port blocks DDC", []int{17, 15, 15, -1, -1, -1}, "confirmed", "unreadable", "yes", "no", false, 1, "unproven"},
		{"cable lost after send", []int{17, -1, -1, -1, -1, -1, -1, -1, -1, -1}, "uncertain", "unreadable", "unsure", "no", false, 1, "unproven"},
		{"sleeping target rolls back twice", []int{17, 15, 17, 17, 15, 17, 17, 17, 17}, "mismatch", "already", "no", "no", false, 2, "unproven"},
		{"target wakes during retry", []int{17, 15, 17, 17, 15, 15, 15, 17, 17}, "confirmed", "confirmed", "yes", "no", false, 3, "observed"},
		{"driver reports failure", []int{17, 15, 15, 15, 17, 17}, "confirmed", "confirmed", "yes", "no", true, 2, "unproven"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, h := checkRig(t, tc.reads...)
			h.fail = tc.fail
			if a.Config.Active {
				t.Fatal("check must own USB changes")
			}
			for _, op := range []string{"resume", "save", "local", "other", "learn", "refresh", "dismiss"} {
				if a.action(Action{Op: op}) != "testing" {
					t.Fatal(op)
				}
			}
			sample(a, nil, nil, 5)
			c := settled(t, a)
			if c.Stage != "checkBack" || c.Out.Result != tc.out {
				t.Fatalf("%+v", c)
			}
			sample(a, present, nil, 3)
			c = settled(t, a)
			if c.Stage != "review" || c.Back.Result != tc.back || c.Out.Attempts > 2 || c.Back.Attempts > 2 {
				t.Fatalf("%+v", c)
			}
			if c.Out.WriteError != tc.fail {
				t.Fatal(c.Out)
			}
			if err := a.action(Action{Op: "observations", Out: tc.screen, Back: "yes", Menu: tc.menu}); err != "" {
				t.Fatal(err)
			}
			if a.Check.Stage != tc.expected || a.Config.Active {
				t.Fatal(a.State)
			}
			sample(a, nil, nil, 8)
			sample(a, present, nil, 8)
			writes(t, &h.simulation, tc.count)
			if len(h.reads) != 0 {
				t.Fatal("unexpected read sequence", h.reads)
			}
		})
	}
}

func TestCheckInterruptions(t *testing.T) {
	for _, why := range []string{"timeout", "pause", "usb", "sleep", "quit"} {
		t.Run(why, func(t *testing.T) {
			a, h := checkRig(t, 17, 15, 17, 17)
			blocked := make(chan struct{})
			stopped := make(chan struct{})
			a.delay = func(ctx context.Context, d time.Duration) bool {
				close(blocked)
				<-ctx.Done()
				close(stopped)
				return false
			}
			sample(a, nil, nil, 5)
			select {
			case <-blocked:
			case <-time.After(time.Second):
				t.Fatal("no write")
			}
			stage := "interrupted"
			switch why {
			case "timeout":
				a.Lock()
				a.Check.until = time.Now().Add(-time.Second)
				a.Unlock()
				sample(a, nil, nil, 1)
				stage = "expired"
			case "sleep":
				a.Lock()
				a.last = a.last.Add(-time.Hour)
				a.Unlock()
				sample(a, present, nil, 1)
			case "usb":
				sample(a, nil, errUnknown, 1)
			case "pause", "quit":
				must(t, a, why)
				stage = "cancelled"
			}
			select {
			case <-stopped:
			case <-time.After(time.Second):
				t.Fatal("late retry")
			}
			sample(a, present, nil, 8)
			if why != "quit" && settled(t, a).Stage != stage {
				t.Fatal(a.Check)
			}
			writes(t, &h.simulation, 1)
		})
	}
}

func TestCheckRefusesUnrelatedInput(t *testing.T) {
	a, h := checkRig(t, 18)
	sample(a, nil, nil, 5)
	if c := settled(t, a); c.Stage != "wrongInput" {
		t.Fatal(c)
	}
	writes(t, &h.simulation, 0)
}
func TestCheckRequiresUSBHereAndStaysPausedAfterRestart(t *testing.T) {
	a, h := fixture(t)
	a.Demo = false
	h.toggle()
	if a.action(Action{Op: "beginCheck"}) != "startHere" {
		t.Fatal()
	}
	h.toggle()
	must(t, a, "beginCheck")
	restart := newController(a.root, h, a.file, false)
	if !restart.Config.valid() || restart.Config.Active || restart.Check != nil {
		t.Fatal(restart.State)
	}
	writes(t, h, 0)
}
