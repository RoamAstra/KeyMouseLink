package main

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) (*Controller, *simulation) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	sim := &simulation{present: true, source: 17}
	a := newController(ctx, sim, filepath.Join(t.TempDir(), "config.json"), true)
	a.Displays, _ = sim.Displays(ctx)
	return a, sim
}

var present = []Device{{ID: "receiver", Name: "Receiver"}}

func sample(a *Controller, ds []Device, err error, n int) {
	a.Lock()
	defer a.Unlock()
	for i := 0; i < n; i++ {
		a.sample(ds, err, time.Now().Round(0))
	}
}
func must(t *testing.T, a *Controller, op string) {
	t.Helper()
	if s := a.action(Action{Op: op}); s != "" {
		t.Fatalf("%s: %s", op, s)
	}
}
func writes(t *testing.T, s *simulation, n int) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for {
		s.Lock()
		got := len(s.writes)
		s.Unlock()
		if got == n {
			return
		}
		if got > n || time.Now().After(deadline) {
			t.Fatalf("want %d writes, got %d", n, got)
		}
		time.Sleep(time.Millisecond)
	}
}
func TestBaselines(t *testing.T) {
	a, s := fixture(t)
	sample(a, present, nil, 2)
	sample(a, nil, nil, 4)
	sample(a, nil, errUnknown, 8)
	sample(a, nil, nil, 8)
	sample(a, []Device{{ID: "unrelated", Name: "Disk"}}, nil, 10)
	must(t, a, "pause")
	sample(a, present, nil, 10)
	must(t, a, "resume")
	sample(a, present, nil, 10)
	a.Lock()
	a.last = a.last.Add(-time.Hour)
	a.Unlock()
	sample(a, nil, nil, 10)
	a.Lock()
	defer a.Unlock()
	if a.Busy || a.baseline.present || !a.baseline.known {
		t.Fatal(a.State)
	}
	writes(t, s, 0)
}
func TestReverseWhileVerifying(t *testing.T) {
	a, s := fixture(t)
	sample(a, present, nil, 1)
	sample(a, nil, nil, 5)
	writes(t, s, 1)
	sample(a, present, nil, 3)
	writes(t, s, 2)
	must(t, a, "pause")
	s.Lock()
	defer s.Unlock()
	if s.writes[0] != 15 || s.writes[1] != 17 {
		t.Fatal(s.writes)
	}
}
func TestCancelQueued(t *testing.T) {
	for _, op := range []string{"pause", "quit", "learn", "cancel"} {
		t.Run(op, func(t *testing.T) {
			a, s := fixture(t)
			sample(a, present, nil, 1)
			a.serial <- struct{}{}
			must(t, a, "other")
			must(t, a, op)
			<-a.serial
			time.Sleep(5 * time.Millisecond)
			writes(t, s, 0)
		})
	}
}
func TestLessonLocksAllWrites(t *testing.T) {
	a, s := fixture(t)
	sample(a, present, nil, 1)
	must(t, a, "learn")
	sample(a, nil, nil, 7)
	if a.action(Action{Op: "other"}) != "learning" {
		t.Fatal()
	}
	sample(a, present, nil, 4)
	a.Lock()
	a.lesson.settle = time.Now().Add(-time.Second)
	a.Unlock()
	sample(a, present, nil, 3)
	if a.Phase != "choose" || len(a.Candidates) != 1 || a.Busy {
		t.Fatal(a.State)
	}
	must(t, a, "cancel")
	sample(a, nil, nil, 7)
	writes(t, s, 0)
}
func TestPersist(t *testing.T) {
	a, s := fixture(t)
	a.Demo = false
	sample(a, present, nil, 2)
	c := a.Config
	c.Local, c.Other = c.Other, c.Local
	if err := a.action(Action{Op: "save", Config: c}); err != "" {
		t.Fatal(err)
	}
	b := newController(a.root, s, a.file, false)
	if b.Config != c {
		t.Fatal(b.Config)
	}
	must(t, b, "pause")
	if newController(a.root, s, a.file, false).Config.Active {
		t.Fatal()
	}
	c.Local = c.Other
	if a.action(Action{Op: "save", Config: c}) != "invalid" {
		t.Fatal()
	}
	if e := os.WriteFile(a.file, []byte("{"), 0600); e != nil {
		t.Fatal(e)
	}
	d := newController(a.root, s, a.file, false)
	if d.Config.Active || d.Status != "badFile" {
		t.Fatal(d.State)
	}
	writes(t, s, 0)
}
func TestHTTP(t *testing.T) {
	a, _ := fixture(t)
	host := "127.0.0.1:48368"
	h := handler(a, host, "secret", func() {})
	for _, tc := range []struct {
		host, origin, secret string
		want                 int
	}{
		{host, "", "", 403}, {"elsewhere.invalid", "", "secret", 403}, {host, "https://elsewhere.invalid", "secret", 403}, {host, "http://" + host, "secret", 200},
	} {
		r := httptest.NewRequest("POST", "http://"+tc.host+"/action", strings.NewReader(`{"Op":"pause"}`))
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-KeyMouseLink", tc.secret)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatal(w.Code)
		}
	}
	if a.Config.Active {
		t.Fatal()
	}
}

func TestStaleBeforeWrite(t *testing.T) {
	a, s := fixture(t)
	sample(a, present, nil, 1)
	a.Lock()
	a.last = a.last.Add(-time.Hour)
	a.Unlock()
	must(t, a, "other")
	deadline := time.Now().Add(time.Second)
	for {
		a.Lock()
		busy, status := a.Busy, a.Status
		a.Unlock()
		if !busy && status == "interrupted" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(status)
		}
		time.Sleep(time.Millisecond)
	}
	writes(t, s, 0)
}

func TestPauseDespiteSaveFailure(t *testing.T) {
	a, _ := fixture(t)
	a.file = filepath.Join(t.TempDir(), "missing", "config.json")
	a.Demo = false
	if a.action(Action{Op: "pause"}) != "pauseError" || a.Config.Active {
		t.Fatal(a.State)
	}
}

func TestFirstPressAndSymmetricPorts(t *testing.T) {
	for _, pair := range [][2]int{{17, 18}, {18, 17}, {15, 16}, {16, 15}, {27, 18}, {23, 25}} {
		for _, op := range []string{"save", "resume"} {
			a, s := fixture(t)
			a.Config.Local, a.Config.Other = pair[0], pair[1]
			s.source = pair[0]
			if op == "resume" {
				must(t, a, "pause")
			}
			if err := a.action(Action{Op: op, Config: a.Config}); err != "" {
				t.Fatal(err)
			}
			// No intervening poll. The first sample already observes removal.
			sample(a, nil, nil, 5)
			writes(t, s, 1)
			sample(a, present, nil, 3)
			writes(t, s, 2)
			must(t, a, "quit")
			s.Lock()
			got := [2]int{s.writes[1], s.writes[0]}
			s.Unlock()
			if got != pair {
				t.Fatalf("%s %v got %v", op, pair, got)
			}
		}
	}
}

func TestRediscoverOnFirstRequest(t *testing.T) {
	a, s := fixture(t)
	a.Displays = nil
	sample(a, present, nil, 3)
	writes(t, s, 0)
	sample(a, nil, nil, 5)
	writes(t, s, 1)
	must(t, a, "quit")
	a, s = fixture(t)
	a.Config.Display = "different"
	sample(a, present, nil, 1)
	sample(a, nil, nil, 5)
	deadline := time.Now().Add(time.Second)
	for {
		a.Lock()
		status, busy := a.Status, a.Busy
		a.Unlock()
		if !busy && status == "missing" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(status)
		}
		time.Sleep(time.Millisecond)
	}
	writes(t, s, 0)
}

func TestConfirmCandidatesBeforeSave(t *testing.T) {
	a, s := fixture(t)
	sample(a, present, nil, 1)
	must(t, a, "learn")
	if a.action(Action{Op: "save", Config: a.Config}) != "learning" {
		t.Fatal("early save ended learning")
	}
	sample(a, nil, nil, 6)
	writes(t, s, 0)
}
