package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"runtime"
	"sync"
	"time"
)

type State struct {
	Language                                        string
	USBNotice, USBSuggestion                        string
	Check                                           *RoundTrip
	Version, OS                                     string
	Config                                          Config
	Displays                                        []Display
	Devices, Candidates                             []Device
	Demo, Login, Scanning, USBError, Busy, Attached bool
	Phase, Status, ScanError                        string
	Remaining, Target                               int
}
type Controller struct {
	sync.Mutex
	State
	hw        Hardware
	file      string
	root      context.Context
	serial    chan struct{}
	usb       sync.Mutex
	lastWrite time.Time
	delay     pauseFn
	cancel    context.CancelFunc
	epoch     uint64
	baseline  edge
	last      time.Time
	lesson    *lesson
	closed    bool
}

func newController(ctx context.Context, h Hardware, file string, demo bool) *Controller {
	a := &Controller{delay: wait, root: ctx, hw: h, file: file, serial: make(chan struct{}, 1)}
	a.State = State{Version: version, OS: runtime.GOOS, Demo: demo, Status: "idle", USBError: true}
	if demo {
		a.Config = Config{Display: "panel", USB: "receiver", Local: 17, Other: 15, Active: true}
	} else {
		a.loadLanguage()
		a.Login = loginEnabled()
		if b, e := os.ReadFile(file); e == nil {
			var c Config
			if json.Unmarshal(b, &c) == nil && c.valid() {
				if history, ok := h.(interface{ legacyUSB(string) usbIdentity }); ok && c.Binding.Model == "" {
					c.Binding = history.legacyUSB(c.USB)
					if c.Binding.Model != "" && a.persist(c) != nil {
						a.Status = "saveError"
					}
				}
				a.Config = c
			} else {
				a.Status = "badFile"
			}
		} else if !os.IsNotExist(e) {
			a.Status = "badFile"
		}
	}
	return a
}
func (a *Controller) enumerate() ([]Device, error) {
	ctx, cancel := context.WithTimeout(a.root, 1500*time.Millisecond)
	defer cancel()
	ds, err := a.hw.Devices(ctx)
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return ds, err
}

func (a *Controller) run() {
	a.Lock()
	a.scan()
	a.Unlock()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		a.usb.Lock()
		ds, err := a.enumerate()
		a.Lock()
		a.sample(ds, err, time.Now().Round(0))
		a.Unlock()
		a.usb.Unlock()
		select {
		case <-a.root.Done():
			return
		case <-ticker.C:
		}
	}
}

// Scans and switches share a single DDC queue. Call scan with the controller locked.
func (a *Controller) scan() {
	a.Scanning = true
	go func() {
		select {
		case a.serial <- struct{}{}:
		case <-a.root.Done():
			return
		}
		defer func() { <-a.serial }()
		a.discover()
	}()
}

// Caller owns the DDC queue. Discovery never requests a source change.
func (a *Controller) discover() {
	ds, e := a.hw.Displays(a.root)
	a.Lock()
	defer a.Unlock()
	a.Scanning = false
	a.Displays = ds
	a.ScanError = ""
	if e != nil {
		a.ScanError = "noDDC"
		if errors.Is(e, errHelper) {
			a.ScanError = "helper"
		}
	}
	if e == nil && len(ds) == 0 {
		a.ScanError = "noDDC"
	}
}

func (a *Controller) hasDisplay(key string) bool {
	for _, d := range a.Displays {
		if d.ID == key {
			return true
		}
	}
	return false
}

func (a *Controller) stop() {
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	a.epoch++
	a.Busy = false
	a.Target = 0
}
func (a *Controller) reset() {
	a.stop()
	a.baseline = edge{}
	a.lesson = nil
	a.Check = nil
	a.Phase = ""
	a.Remaining = 0
	a.Candidates = nil
	a.Status = "idle"
}
func (a *Controller) sample(ds []Device, err error, now time.Time) {
	if a.closed {
		return
	}
	delta := now.Sub(a.last)
	if err != nil || delta > gap || delta < 0 {
		a.finishCheck("interrupted")
		if a.Busy {
			a.stop()
			a.Status = "interrupted"
		}
		a.baseline = edge{}
		if a.lesson != nil {
			a.reset()
			a.Status = "interrupted"
		}
	}
	a.last = now
	a.USBError = err != nil
	if err != nil {
		return
	}
	if a.lesson != nil {
		a.Devices = ds
		a.Phase, a.Candidates = a.lesson.observe(ds, now)
		a.Remaining = int(a.lesson.until.Sub(now).Seconds()) + 1
		if a.Phase == "timeout" {
			a.reset()
			a.Status = "timeout"
		}
		if a.Phase == "choose" {
			a.lesson = nil
		}
		return
	}
	wasBlocked := a.usbBlocked()
	a.observeUSB(ds)
	if a.usbBlocked() {
		a.finishCheck("interrupted")
		if !wasBlocked && a.Busy {
			a.stop()
			a.Status = "interrupted"
		}
		a.baseline = edge{}
		return
	}
	if a.Check.running() {
		a.checkSample(now)
		return
	}
	if a.Phase != "" || !a.Config.Active {
		return
	}
	if a.baseline.known && a.Attached != a.baseline.present && a.Busy {
		a.stop()
		a.Status = "interrupted"
	}
	if a.baseline.observe(a.Attached) {
		target := a.Config.Other
		if a.Attached {
			target = a.Config.Local
		}
		a.request(target)
	}
}

func (a *Controller) request(target int) {
	a.stop()
	ctx, cancel := context.WithCancel(a.root)
	a.cancel = cancel
	a.Target = target
	a.Busy = true
	a.Status = "reading"
	key, epoch := a.Config.Display, a.epoch
	go func() {
		select {
		case a.serial <- struct{}{}:
		case <-ctx.Done():
			return
		}
		defer func() { <-a.serial }()
		update := func(status string, n int) {
			a.Lock()
			defer a.Unlock()
			if a.epoch != epoch {
				return
			}
			// Ignore late work immediately after sleep, even if the USB ticker
			// has not had a chance to reset the baseline yet.
			elapsed := time.Now().Round(0).Sub(a.last)
			if a.Check.running() {
				if !time.Now().Round(0).Before(a.Check.until) {
					a.finishCheck("expired")
					return
				}
				if elapsed > gap || elapsed < 0 {
					a.finishCheck("interrupted")
					return
				}
				a.recordCheck(status, n)
				if a.epoch != epoch {
					return
				}
			}
			if status == "sent" {
				return
			}
			if status == "writing" && (elapsed > gap || elapsed < 0) {
				a.stop()
				a.Status = "interrupted"
				return
			}
			if status == "writing" {
				a.lastWrite = time.Now()
			}
			a.Status = status
			if n != 0 || status == "unreadable" || status == "uncertain" || status == "verifying" {
				for i, d := range a.Displays {
					if d.ID == key {
						a.Displays[i].Current = n
					}
				}
			}
		}
		a.Lock()
		// Login may precede monitor discovery. On a real request retry the
		// scan once, and only proceed with the originally saved identity.
		rescan := !a.hasDisplay(key) && ctx.Err() == nil
		if rescan {
			a.Scanning = true
		}
		a.Unlock()
		if rescan {
			a.discover()
		}
		a.Lock()
		if a.epoch != epoch {
			a.Unlock()
			return
		}
		if !a.hasDisplay(key) {
			a.finishCheck("interrupted")
			a.Status = "missing"
			a.Busy = false
			a.Unlock()
			return
		}
		recent := time.Since(a.lastWrite) < 8*time.Second
		a.Unlock()
		switchInput(ctx, a.hw, key, target, recent, a.delay, update)
		a.Lock()
		defer a.Unlock()
		if a.epoch == epoch {
			if a.Check.running() && a.Check.Stage == "checkReturn" {
				a.finishCheck("review")
			}
			a.Busy = false
		}
	}()
}

type Action struct {
	Language        string
	Out, Back, Menu string
	Op              string
	Config          Config
	Value           bool
	ConfirmUSB      bool
}

func (a *Controller) action(p Action) string {
	// Serialize a fresh baseline with polling. A sample taken before Save
	// must never be delivered after it, and the very next press must count.
	baseline := p.Op == "resume" || p.Op == "save" || p.Op == "confirmPort"
	if baseline || p.Op == "beginCheck" {
		a.usb.Lock()
		defer a.usb.Unlock()
	}
	a.Lock()
	defer a.Unlock()
	if a.closed {
		return "closed"
	}
	if p.Op == "language" {
		return a.setLanguage(p.Language)
	}
	if a.Check.running() {
		switch p.Op {
		case "quit", "toggle":
		case "pause", "cancel":
			a.finishCheck("cancelled")
			return ""
		default:
			return "testing"
		}
	}
	c := p.Config
	switch p.Op {
	case "beginCheck":
		return a.beginCheck()
	case "observations":
		return a.observations(p)
	case "dismiss":
		a.Check = nil
	case "refresh":
		if a.Scanning || a.Busy {
			return "busy"
		}
		a.scan()
	case "learn":
		if a.USBError || len(a.Devices) == 0 {
			return "noUSB"
		}
		a.reset()
		a.lesson = newLesson(a.Devices, time.Now().Round(0))
		a.Phase = "away"
		a.Remaining = 60
	case "cancel":
		a.reset()
	case "pause", "resume", "save", "confirmPort":
		if p.Op == "save" && a.lesson != nil {
			return "learning"
		}
		if p.Op == "confirmPort" {
			if a.Phase != "" || a.USBError || c.USB == "" || c.USB != a.USBSuggestion {
				return "usbConfirm"
			}
			// A click in a stale tab must not resume switching or change inputs.
			c = a.Config
			c.USB = p.Config.USB
		} else if p.Op != "save" {
			c = a.Config
			c.Active = p.Op == "resume"
			if c.Active && a.Phase != "" {
				return "learning"
			}
		} else if !a.hasDisplay(c.Display) {
			return "missing"
		}
		if !c.valid() {
			return "invalid"
		}
		// Stop stale work before refreshing the snapshot or syncing a file.
		if a.Busy {
			a.Status = "interrupted"
		}
		a.stop()
		if baseline {
			ds, err := a.enumerate()
			if err != nil {
				a.sample(nil, err, time.Now().Round(0))
				return "unknownUSB"
			}
			a.last = time.Now().Round(0)
			a.USBError = false
			if msg := a.prepareUSB(ds, p, &c); msg != "" {
				return msg
			}
		}
		if a.persist(c) != nil {
			if p.Op == "pause" {
				a.reset()
				a.Config.Active = false
				a.Status = "pauseError"
				return "pauseError"
			}
			a.Status = "saveError"
			return "saveError"
		}
		a.reset()
		a.Config = c
		a.observeUSB(a.Devices)
		if c.Active {
			a.baseline.observe(a.Attached)
		}
		a.Status = "saved"
	case "local", "other":
		if a.Phase != "" {
			return "learning"
		}
		if !a.Config.valid() {
			return "invalid"
		}
		target := a.Config.Local
		if p.Op == "other" {
			target = a.Config.Other
		}
		if a.Busy && a.Target == target {
			return "busy"
		}
		a.request(target)
	case "login":
		if a.Demo || setLogin(p.Value) != nil {
			return "loginError"
		}
		a.Login = loginEnabled()
		if a.Login != p.Value {
			return "loginError"
		}
	case "toggle":
		if !a.Demo {
			return "invalid"
		}
		a.hw.(*simulation).toggle()
	case "quit":
		a.stop()
		a.closed = true
	default:
		return "invalid"
	}
	return ""
}
