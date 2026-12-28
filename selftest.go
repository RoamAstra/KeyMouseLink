package main

import (
	"encoding/json"
	"time"
)

// A check owns at most two stable USB edges. It never restores automatic
// control on its own, including after timeout, restart or a lost sample.
type RoundTrip struct {
	Stage     string
	Out, Back Leg
	Menu      string
	Seconds   int
	until     time.Time
}
type Leg struct {
	From, Target, Readback int
	Attempts, Sent         int
	WriteError             bool
	Result, Seen           string
}

func (c *RoundTrip) running() bool {
	return c != nil && (c.Stage == "checkAway" || c.Stage == "checkBack" || c.Stage == "checkReturn")
}
func (c *RoundTrip) leg() *Leg {
	if c.Stage == "checkReturn" {
		return &c.Back
	}
	return &c.Out
}

func (a *Controller) persist(c Config) error {
	if a.Demo {
		return nil
	}
	data, _ := json.MarshalIndent(c, "", "  ")
	return atomicFile(a.file, data)
}

// Called with both USB sampling and state locked.
func (a *Controller) beginCheck() string {
	if a.Busy || a.Scanning || a.Phase != "" || a.Check.running() {
		return "busy"
	}
	if !a.Config.valid() || !a.hasDisplay(a.Config.Display) {
		return "missing"
	}
	ds, err := a.enumerate()
	now := time.Now().Round(0)
	if err != nil {
		a.sample(nil, err, now)
		return "unknownUSB"
	}
	a.last = now
	a.USBError = false
	a.observeUSB(ds)
	if a.usbBlocked() {
		a.baseline = edge{}
		return a.USBNotice
	}
	if !a.Attached {
		return "startHere"
	}
	c := a.Config
	if c.Active {
		c.Active = false
		if a.persist(c) != nil {
			return "saveError"
		}
	}
	a.reset()
	a.Config = c
	a.baseline.observe(true)
	a.Check = &RoundTrip{Stage: "checkAway", Out: Leg{Target: c.Other}, Back: Leg{Target: c.Local}, Seconds: 90, until: now.Add(90 * time.Second)}
	return ""
}

func (a *Controller) finishCheck(reason string) {
	if !a.Check.running() {
		return
	}
	a.stop()
	a.Check.Stage = reason
	a.Check.Seconds = 0
	a.baseline = edge{}
	a.Status = "paused"
}

func (a *Controller) checkSample(now time.Time) {
	c := a.Check
	if !now.Before(c.until) {
		a.finishCheck("expired")
		return
	}
	c.Seconds = int(c.until.Sub(now).Seconds()) + 1
	if a.Attached != a.baseline.present && a.Busy {
		// A quick reversal cancels the previous leg even before debounce.
		a.stop()
		a.Status = "interrupted"
		if c.Stage == "checkReturn" {
			a.finishCheck("interrupted")
			return
		}
	}
	if !a.baseline.observe(a.Attached) {
		return
	}
	switch c.Stage {
	case "checkAway":
		c.Stage = "checkBack"
		a.request(c.Out.Target)
	case "checkBack":
		c.Stage = "checkReturn"
		a.request(c.Back.Target)
	default:
		a.finishCheck("interrupted")
	}
}

func (a *Controller) recordCheck(status string, n int) {
	c := a.Check
	leg := c.leg()
	switch status {
	case "writing":
		// Never override a third input selected during the check.
		if n != a.Config.Local && n != a.Config.Other {
			a.finishCheck("wrongInput")
			return
		}
		if leg.Attempts == 0 {
			leg.From = n
		}
		leg.Attempts++
	case "sent":
		leg.Sent++
	case "writeError":
		leg.WriteError = true
	case "confirmed", "already", "unreadable", "uncertain", "mismatch":
		leg.Result = status
		leg.Readback = n
	}
}

func (a *Controller) observations(p Action) string {
	c := a.Check
	if c == nil || c.Stage != "review" {
		return "invalid"
	}
	for _, v := range []string{p.Out, p.Back, p.Menu} {
		if v != "yes" && v != "no" && v != "unsure" {
			return "invalid"
		}
	}
	c.Out.Seen = p.Out
	c.Back.Seen = p.Back
	c.Menu = p.Menu
	c.Stage = "unproven"
	proof := func(l Leg, from int) bool {
		return l.From == from && l.Sent > 0 && l.Result == "confirmed" && l.Seen == "yes"
	}
	if p.Menu == "no" && proof(c.Out, c.Back.Target) && proof(c.Back, c.Out.Target) {
		c.Stage = "observed"
	}
	return ""
}
