package main

import "strings"

// ID remains the exact v0.1.0 locator hash. Identity is server-derived and
// never includes a raw path, VID/PID pair or device serial in the settings.
type Device struct {
	ID, Name string
	identity usbIdentity
}

type usbIdentity struct {
	Model, Serial string
}

func usbDevice(locator, name, model, serial string) Device {
	k := usbIdentity{Model: id(model)}
	serial = strings.TrimSpace(serial)
	switch strings.ToLower(serial) {
	case "", "none", "unknown", "(null)", "n/a", "default", "0123456789", "1234567890":
	default:
		if strings.Trim(serial, "0") != "" {
			k.Serial = id(model + "/" + serial)
		}
	}
	return Device{ID: id(locator), Name: name, identity: k}
}

func byID(ds []Device, key string) Device {
	for _, d := range ds {
		if d.ID == key {
			return d
		}
	}
	return Device{}
}

// An empty match without a warning is a genuine absence. A warning is
// indeterminate, never a departure. A suggestion is NOT a match.
type usbResult struct {
	device              Device
	warning, suggestion string
}

func resolveUSB(ds []Device, key string, k usbIdentity) usbResult {
	if key == "" {
		return usbResult{}
	}
	if k.Model == "" {
		d := byID(ds, key)
		if d.ID == "" || d.identity.Model == "" {
			return usbResult{device: d} // legacy locator, demo or test device
		}
		k = d.identity
	}
	var found Device
	n := 0
	uncertain := false
	for _, d := range ds {
		if d.identity.Model != k.Model {
			continue
		}
		if k.Serial != "" && d.identity.Serial != k.Serial {
			// Never downgrade a serial to VID/PID or trust a replacement
			// occupying the old socket. Other known serials are independent.
			if d.ID == key || d.identity.Serial == "" {
				uncertain = true
			}
			continue
		}
		n++
		found = d
	}
	switch {
	case n > 1:
		return usbResult{warning: "usbAmbiguous"}
	case n == 0 && uncertain:
		return usbResult{warning: "usbMismatch"}
	case n == 0:
		return usbResult{}
	case k.Serial != "":
		return usbResult{device: found}
	case found.identity.Serial != "":
		return usbResult{warning: "usbMismatch"}
	case found.ID == key:
		return usbResult{device: found}
	default:
		// A lone receiver elsewhere can still be a different unit.
		return usbResult{warning: "usbMoved", suggestion: found.ID}
	}
}

// Observe an old locator on its original port before attempting migration.
// If a serial follows the device, refresh the locator for older readers.
func (a *Controller) observeUSB(ds []Device) {
	a.Devices = ds
	c := a.Config
	r := resolveUSB(ds, c.USB, c.Binding)
	a.USBNotice, a.USBSuggestion = r.warning, r.suggestion
	a.Attached = r.device.ID != ""
	if r.warning == "usbAmbiguous" && !c.ConfirmUSB {
		c.ConfirmUSB = true // a duplicated serial must not become trusted again by unplugging one
	}
	if c.ConfirmUSB {
		a.Attached = false
		a.USBSuggestion = ""
		if r.warning != "usbAmbiguous" {
			a.USBNotice = "usbConfirm"
		}
	} else if a.Attached {
		c.USB, c.Binding = r.device.ID, r.device.identity
	} else if c.USB != "" && c.Binding.Model == "" && !a.Demo && a.USBNotice == "" {
		// v0.1.0 stored only a hash; there is no way to infer the model
		// from it. Keep listening for an exact return on the original port.
		a.USBNotice = "usbLegacy"
	}
	if c != a.Config {
		a.Config = c
		if a.persist(c) != nil {
			a.Status = "saveError"
		}
	}
}

func (a *Controller) usbBlocked() bool {
	return a.USBNotice != "" && a.USBNotice != "usbLegacy"
}

// Validate a selection against a fresh enumeration while holding both locks.
// Derive all binding evidence locally, including when the user confirms a move.
func (a *Controller) prepareUSB(ds []Device, p Action, c *Config) string {
	previous := byID(a.Devices, c.USB)
	a.observeUSB(ds)
	if a.usbBlocked() {
		a.baseline = edge{}
	}
	switch p.Op {
	case "resume":
		if a.usbBlocked() {
			return a.USBNotice
		}
		*c = a.Config
		c.Active = true
		return ""
	case "confirmPort":
		if a.USBSuggestion != c.USB {
			return "usbConfirm"
		}
	}
	selected := byID(ds, c.USB)
	if selected.ID == "" {
		if c.USB != a.Config.USB || a.usbBlocked() {
			return "missing"
		}
		c.Binding = a.Config.Binding
	} else {
		if previous.ID != "" && previous.identity != selected.identity {
			return "usbMismatch"
		}
		r := resolveUSB(ds, selected.ID, selected.identity)
		if r.warning != "" {
			return r.warning
		}
		if a.usbBlocked() && p.Op != "confirmPort" && !p.ConfirmUSB {
			return a.USBNotice
		}
		c.Binding = selected.identity
	}
	c.ConfirmUSB = false
	return ""
}
