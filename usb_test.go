package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// All identities in these tests are synthetic. Only the DDC endpoints and
// enumeration source are simulated; save, reload, debounce and switching are real.
type usbRig struct {
	simulation
	ds      []Device
	history []string
	err     error
}

func (r *usbRig) Devices(context.Context) ([]Device, error) { return r.ds, r.err }
func (r *usbRig) legacyUSB(key string) usbIdentity          { return windowsLegacyIdentity(r.history, key) }

func usbController(t *testing.T, r *usbRig, file string) *Controller {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	a := newController(ctx, r, file, false)
	a.Displays, _ = r.Displays(ctx)
	a.delay = func(ctx context.Context, _ time.Duration) bool { return ctx.Err() == nil }
	return a
}
func usbFixture(t *testing.T, ds []Device) (*Controller, *usbRig) {
	t.Helper()
	r := &usbRig{ds: ds}
	r.source = 17
	a := usbController(t, r, filepath.Join(t.TempDir(), "config.json"))
	sample(a, ds, nil, 1)
	return a, r
}
func bindUSB(t *testing.T, a *Controller, key string) {
	t.Helper()
	c := Config{USB: key, Display: "panel", Local: 17, Other: 15, Active: true}
	if msg := a.action(Action{Op: "save", Config: c, ConfirmUSB: true}); msg != "" {
		t.Fatal(msg)
	}
}
func roundTripUSB(t *testing.T, a *Controller, r *usbRig, here, away []Device) {
	t.Helper()
	sample(a, away, nil, 4)
	writes(t, &r.simulation, 0)
	sample(a, away, nil, 1)
	writes(t, &r.simulation, 1)
	sample(a, here, nil, 2)
	writes(t, &r.simulation, 1)
	sample(a, here, nil, 1)
	writes(t, &r.simulation, 2)
	must(t, a, "quit")
	r.Lock()
	defer r.Unlock()
	if fmt.Sprint(r.writes) != "[15 17]" {
		t.Fatal(r.writes)
	}
}
func learnUSB(t *testing.T, a *Controller, r *usbRig, back []Device) {
	t.Helper()
	must(t, a, "learn")
	sample(a, nil, nil, 5)
	sample(a, back, nil, 3)
	a.lesson.settle = time.Now().Add(-time.Second)
	sample(a, back, nil, 1)
	if a.Phase != "choose" || len(a.Candidates) != 1 || a.Candidates[0] != back[0] {
		t.Fatal(a.State)
	}
	writes(t, &r.simulation, 0)
	r.ds = back
	bindUSB(t, a, a.Candidates[0].ID)
}

const winRoot = `USB\ROOT_HUB30\fixture`
const winOld = `USB\VID_A1B2&PID_C3D4\7&ABCD&0&3`
const winNew = `USB\VID_A1B2&PID_C3D4\7&ABCD&0&6`

func winDevices(t *testing.T, paths ...string) []Device {
	t.Helper()
	ds, e := windowsUSB(append([]string{winRoot}, paths...))
	if e != nil {
		t.Fatal(e)
	}
	return ds
}
func macDevices(t *testing.T, loc int, serial string) []Device {
	t.Helper()
	raw := fmt.Sprintf(`+-o Root <class IORegistryEntry>
 +-o Mouse@01 <class IOUSBHostDevice>
  "locationID" = %d
  "idVendor" = 321
  "idProduct" = 654
  "USB Serial Number" = "%s"
  +-o Child@02 <class IOUSBHostInterface>
   "idVendor" = 321
   "idProduct" = 654
   "locationID" = %d`, loc, serial, loc)
	ds, e := macUSB(raw)
	if e != nil || len(ds) != 1 {
		t.Fatal(ds, e)
	}
	return ds
}

func TestWindowsMoveAndConfirm(t *testing.T) {
	before := winDevices(t, winOld, `USB\VID_A1B2&PID_C3D4&MI_01\child`, winOld)
	after := winDevices(t, winNew, `USB\VID_A1B2&PID_C3D4&MI_00\child`)
	if len(before) != 1 || len(after) != 1 || before[0].ID != id(winOld) || before[0].identity.Serial != "" {
		t.Fatal(before, after)
	}
	for _, scenario := range []string{"learn-restart", "manual-live", "legacy-history", "learn-across-ports"} {
		t.Run(scenario, func(t *testing.T) {
			a, r := usbFixture(t, before)
			switch scenario {
			case "learn-restart":
				learnUSB(t, a, r, before)
				a = usbController(t, r, a.file)
			case "manual-live":
				bindUSB(t, a, before[0].ID)
				sample(a, nil, nil, 2)
			case "legacy-history":
				legacyConfig(t, a.file, id(winOld))
				r.history = []string{winRoot, winNew, winOld}
				a = usbController(t, r, a.file)
			case "learn-across-ports":
				learnUSB(t, a, r, after)
				roundTripUSB(t, a, r, after, nil)
				return
			}
			r.ds = after
			sample(a, after, nil, 8)
			if a.Attached || a.USBNotice != "usbMoved" || a.USBSuggestion != id(winNew) || a.baseline.known || a.Busy {
				t.Fatal(a.State)
			}
			if a.action(Action{Op: "beginCheck"}) != "usbMoved" || a.action(Action{Op: "resume"}) != "usbMoved" {
				t.Fatal(a.State)
			}
			sample(a, nil, nil, 7)
			sample(a, after, nil, 6)
			writes(t, &r.simulation, 0)
			c := a.Config
			c.USB = a.USBSuggestion
			if msg := a.action(Action{Op: "save", Config: c}); msg != "usbMoved" {
				t.Fatal(msg)
			}
			if msg := a.action(Action{Op: "confirmPort", Config: Config{USB: c.USB}}); msg != "" {
				t.Fatal(msg)
			}
			if a.USBNotice != "" || !a.Attached || a.Config.USB != id(winNew) {
				t.Fatal(a.State)
			}
			a = usbController(t, r, a.file)
			sample(a, after, nil, 6)
			roundTripUSB(t, a, r, after, winDevices(t))
		})
	}
}
func legacyConfig(t *testing.T, file, key string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(fmt.Sprintf(`{"Display":"panel","USB":"%s","Local":17,"Other":15,"Active":true}`, key)), 0600); err != nil {
		t.Fatal(err)
	}
}
func TestSerialMigrationAndMoves(t *testing.T) {
	before, after := macDevices(t, 101, "fictional-unit"), macDevices(t, 202, "fictional-unit")
	for _, scenario := range []string{"learn-restart", "manual-live", "legacy-original-port", "legacy-already-moved", "learn-across-ports", "self-check", "pause-resume"} {
		t.Run(scenario, func(t *testing.T) {
			a, r := usbFixture(t, before)
			switch scenario {
			case "learn-restart":
				learnUSB(t, a, r, before)
				a = usbController(t, r, a.file)
			case "manual-live":
				bindUSB(t, a, before[0].ID)
				sample(a, nil, nil, 3)
			case "legacy-original-port", "legacy-already-moved":
				legacyConfig(t, a.file, id("101/321/654"))
				a = usbController(t, r, a.file)
				if scenario == "legacy-already-moved" {
					r.ds = after
					sample(a, after, nil, 7)
					if a.Attached || a.USBNotice != "usbLegacy" || a.USBSuggestion != "" {
						t.Fatal(a.State)
					}
					writes(t, &r.simulation, 0)
					bindUSB(t, a, after[0].ID)
				} else {
					sample(a, before, nil, 2)
				}
				a = usbController(t, r, a.file)
			case "learn-across-ports":
				learnUSB(t, a, r, after)
			case "self-check":
				bindUSB(t, a, before[0].ID)
				r.ds = after
				must(t, a, "beginCheck")
				sample(a, nil, nil, 5)
				settled(t, a)
				sample(a, after, nil, 3)
				if c := settled(t, a); c.Stage != "review" || a.Config.Active {
					t.Fatal(c)
				}
				writes(t, &r.simulation, 2)
				return
			case "pause-resume":
				bindUSB(t, a, before[0].ID)
				must(t, a, "pause")
				r.ds = after
				must(t, a, "resume")
			}
			sample(a, after, nil, 7)
			if !a.Attached || a.Config.USB != after[0].ID || a.Config.Binding.Serial == "" || a.USBNotice != "" {
				t.Fatal(a.State)
			}
			data, err := os.ReadFile(a.file)
			if err != nil || strings.Contains(string(data), "fictional-unit") {
				t.Fatal("raw serial in config or no config")
			}
			if usbController(t, r, a.file).Config != a.Config {
				t.Fatal("updated binding not persisted")
			}
			roundTripUSB(t, a, r, after, nil)
		})
	}
}
func TestAmbiguousDevices(t *testing.T) {
	for _, serial := range []string{"", "duplicated"} {
		t.Run("serial-"+serial, func(t *testing.T) {
			before := macDevices(t, 101, serial)
			other := macDevices(t, 202, serial)
			both := append([]Device{other[0]}, before...)
			a, r := usbFixture(t, before)
			bindUSB(t, a, before[0].ID)
			r.ds = both
			sample(a, both, nil, 6)
			if a.USBNotice != "usbAmbiguous" || !a.Config.ConfirmUSB || a.USBSuggestion != "" {
				t.Fatal(a.State)
			}
			if a.action(Action{Op: "save", Config: a.Config, ConfirmUSB: true}) != "usbAmbiguous" {
				t.Fatal("saved duplicate")
			}
			a = usbController(t, r, a.file)
			sample(a, other, nil, 7)
			sample(a, nil, nil, 8)
			sample(a, other, nil, 8)
			if a.USBNotice != "usbConfirm" || a.Attached || a.Busy || a.baseline.known {
				t.Fatal(a.State)
			}
			writes(t, &r.simulation, 0)
			r.ds = before
			sample(a, before, nil, 3)
			bindUSB(t, a, before[0].ID)
			roundTripUSB(t, a, r, before, nil)
		})
	}
}
func TestDistinctSerialsAndMissingIdentity(t *testing.T) {
	a1, a2, b := macDevices(t, 101, "first"), macDevices(t, 202, "first"), macDevices(t, 303, "second")
	a, r := usbFixture(t, a1)
	bindUSB(t, a, a1[0].ID)
	for _, other := range [][]Device{macDevices(t, 101, "second"), macDevices(t, 101, ""), macDevices(t, 202, "")} {
		sample(a, other, nil, 7)
		if a.USBNotice != "usbMismatch" || a.Attached || a.USBSuggestion != "" {
			t.Fatal(a.State)
		}
	}
	both := append([]Device{b[0]}, a2...)
	sample(a, both, nil, 8)
	if !a.Attached || a.Config.USB != a2[0].ID {
		t.Fatal(a.State)
	}
	roundTripUSB(t, a, r, both, b)
}
func TestEnumerationFailureAfterRebind(t *testing.T) {
	after := winDevices(t, winNew)
	a, r := usbFixture(t, after)
	bindUSB(t, a, after[0].ID)
	for _, lines := range [][]string{nil, {winRoot, `USB\VID_A1B2&PID_C3D4&MI_00\orphan`}, {winRoot, `USB\VID_BAD`}} {
		ds, err := windowsUSB(lines)
		if err == nil {
			t.Fatal(lines)
		}
		sample(a, ds, err, 7)
	}
	sample(a, nil, nil, 8)
	writes(t, &r.simulation, 0)
	if !a.baseline.known || a.baseline.present || a.Busy {
		t.Fatal(a.State)
	}
	sample(a, nil, errUnknown, 1)
	sample(a, after, nil, 1)
	roundTripUSB(t, a, r, after, nil)
}

func TestStaleNewPortButton(t *testing.T) {
	before, after := winDevices(t, winOld), winDevices(t, winNew)
	for _, name := range []string{"gone", "ambiguous", "enumeration-error", "paused", "different-candidate"} {
		t.Run(name, func(t *testing.T) {
			a, r := usbFixture(t, before)
			bindUSB(t, a, before[0].ID)
			r.ds = after
			sample(a, after, nil, 2)
			if !strings.Contains(a.menu()[statusItem].text, "USB") {
				t.Fatal(a.menu())
			}
			p := Action{Op: "confirmPort", Config: Config{USB: a.USBSuggestion, Display: "unexpected", Active: true}}
			switch name {
			case "gone":
				r.ds = nil
			case "ambiguous":
				r.ds = winDevices(t, winNew, winOld)
			case "enumeration-error":
				r.err = errUnknown
			case "paused":
				must(t, a, "pause")
			case "different-candidate":
				r.ds = winDevices(t, `USB\VID_A1B2&PID_C3D4\7&ABCD&0&5`)
			}
			msg := a.action(p)
			if name == "paused" {
				if msg != "" || a.Config.Active || a.Config.USB != after[0].ID {
					t.Fatal(msg, a.Config)
				}
			} else if msg == "" || a.Config.USB != before[0].ID {
				t.Fatal(msg, a.Config)
			}
			if a.Config.Display != "panel" || a.Config.Local != 17 || a.Config.Other != 15 || a.Busy {
				t.Fatal(a.State)
			}
			writes(t, &r.simulation, 0)
		})
	}
}

func TestUSBInterruptedByAmbiguity(t *testing.T) {
	one := macDevices(t, 12, "same")
	both := append(macDevices(t, 13, "same"), one...)
	for _, op := range []string{"auto", "check"} {
		t.Run(op, func(t *testing.T) {
			a, r := usbFixture(t, one)
			bindUSB(t, a, one[0].ID)
			if op == "check" {
				must(t, a, "beginCheck")
			}
			a.serial <- struct{}{}
			sample(a, nil, nil, 5)
			if !a.Busy {
				t.Fatal(a.State)
			}
			sample(a, both, nil, 1)
			<-a.serial
			if a.Busy || a.USBNotice != "usbAmbiguous" || a.Check.running() {
				t.Fatal(a.State)
			}
			writes(t, &r.simulation, 0)
		})
	}
}

func TestLearningDoesNotMisidentifyCompanions(t *testing.T) {
	dupes := winDevices(t, winOld, winNew)
	now := time.Now()
	l := newLesson(dupes, now)
	if phase, _ := l.observe(dupes[:1], now); phase != "usbAmbiguous" {
		t.Fatal(phase)
	}
	actual := winDevices(t, `USB\VID_B5C6&PID_E7F8\DemoUnit`)
	all := append(dupes, actual...)
	a, r := usbFixture(t, all)
	must(t, a, "learn")
	sample(a, dupes, nil, 5)
	sample(a, all, nil, 3)
	a.lesson.settle = time.Now().Add(-time.Second)
	sample(a, all, nil, 1)
	if len(a.Candidates) != 1 || a.Candidates[0].ID != actual[0].ID {
		t.Fatal(a.State)
	}
	writes(t, &r.simulation, 0)
}

func TestWindowsStableSerialAndCase(t *testing.T) {
	old := winDevices(t, `USB\VID_A1B2&PID_C3D4\DemoUnit`)
	moved := winDevices(t, `USB\VID_A1B2&PID_C3D4\OtherUnit`, `USB\VID_a1b2&PID_c3d4\DEMOUNIT`)
	a, r := usbFixture(t, old)
	bindUSB(t, a, old[0].ID)
	sample(a, moved, nil, 6)
	if !a.Attached || a.Config.Binding.Serial == "" || a.Config.USB != id(`USB\VID_a1b2&PID_c3d4\DEMOUNIT`) {
		t.Fatal(a.State)
	}
	roundTripUSB(t, a, r, moved, winDevices(t, `USB\VID_A1B2&PID_C3D4\OtherUnit`))
}
