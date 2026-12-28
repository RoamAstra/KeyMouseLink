package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	version  = "0.1.1"
	appID    = "org.keymouselink.community"
	interval = 300 * time.Millisecond
	gap      = 2 * time.Second
)

type Display struct {
	ID, Name string
	Current  int
	Sources  []int
}
type Config struct {
	Display, USB string
	Local, Other int
	Active       bool
	Binding      usbIdentity
	ConfirmUSB   bool `json:",omitempty"`
}

func (c Config) valid() bool {
	return c.Display != "" && c.USB != "" && validCode(c.Local) && validCode(c.Other) && c.Local != c.Other
}
func validCode(n int) bool { return n > 0 && n <= 255 }
func id(s string) string   { return fmt.Sprintf("%x", sha256.Sum256([]byte(s)))[:24] }

type Hardware interface {
	Devices(context.Context) ([]Device, error)
	Displays(context.Context) ([]Display, error)
	Read(context.Context, string) (int, error)
	Write(context.Context, string, int) error
}

func sorted(ds []Device) []Device {
	sort.Slice(ds, func(i, j int) bool { return ds[i].Name+ds[i].ID < ds[j].Name+ds[j].ID })
	return ds
}

var sourcesPattern = regexp.MustCompile(`(?i)(?:^|[ ()\t\r\n])60\s*\(([a-f0-9\s]+)\)`)

func sources(raw string) []int {
	m := sourcesPattern.FindStringSubmatch(raw)
	if len(m) < 2 {
		return nil
	}
	var out []int
	for _, s := range strings.Fields(m[1]) {
		n, e := strconv.ParseUint(s, 16, 8)
		if e == nil && n != 0 {
			out = append(out, int(n))
		}
	}
	return out
}

// A lost sample ends the observation window. The next success is a baseline.
type edge struct {
	known, present bool
	count          int
}

func (e *edge) observe(here bool) bool {
	if !e.known {
		*e = edge{known: true, present: here}
		return false
	}
	if here == e.present {
		e.count = 0
		return false
	}
	e.count++
	if (here && e.count >= 3) || (!here && e.count >= 5) {
		e.present = here
		e.count = 0
		return true
	}
	return false
}

type track struct {
	edge
	gone, back bool
}
type lesson struct {
	initial []Device
	devices map[string]*track
	until   time.Time
	settle  time.Time
}

func newLesson(ds []Device, now time.Time) *lesson {
	l := &lesson{initial: ds, devices: map[string]*track{}, until: now.Add(time.Minute)}
	for _, d := range ds {
		if resolveUSB(ds, d.ID, d.identity).warning != "" {
			continue
		}
		l.devices[d.ID] = &track{edge: edge{known: true, present: true}}
	}
	return l
}
func (l *lesson) observe(ds []Device, now time.Time) (phase string, candidates []Device) {
	if !now.Before(l.until) {
		return "timeout", nil
	}
	phase = "away"
	for _, d := range l.initial {
		t := l.devices[d.ID]
		if t == nil {
			if byID(ds, d.ID).ID == "" {
				phase = "usbAmbiguous"
			}
			continue
		}
		r := resolveUSB(ds, d.ID, d.identity)
		// Learning is read-only. A move after a stable removal may be
		// suggested here, but it still requires an explicit save.
		if t.gone && r.suggestion != "" {
			r.device = byID(ds, r.suggestion)
		}
		if r.warning != "" && r.device.ID == "" {
			// A conflict or identity change cannot prove a departure.
			t.count = 0
			if r.warning == "usbAmbiguous" {
				phase = r.warning
			}
			continue
		}
		here := r.device.ID != ""
		if t.observe(here) {
			if !here {
				t.gone = true
				t.back = false
			} else if t.gone {
				t.back = true
			}
		}
		if t.gone {
			phase = "back"
		}
		if t.back && here {
			candidates = append(candidates, r.device)
		}
	}
	if len(candidates) == 0 {
		l.settle = time.Time{}
		return phase, nil
	}
	// Allow composite receivers to re-enumerate before showing all matches.
	if l.settle.IsZero() {
		l.settle = now.Add(1500 * time.Millisecond)
	}
	if now.Before(l.settle) {
		return "settling", nil
	}
	return "choose", candidates
}
