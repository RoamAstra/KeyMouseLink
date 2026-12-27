package main

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

var (
	errHelper  = errors.New("DDC helper missing")
	errUnknown = errors.New("unknown hardware state")
	vidpid     = regexp.MustCompile(`(?i)^USB\\VID_([0-9a-f]{4})&PID_([0-9a-f]{4})[^\\]*\\.+`)
)

func windowsUSB(lines []string) ([]Device, error) {
	if len(lines) == 0 {
		return nil, errUnknown
	}
	var ds []Device
	for _, path := range lines {
		m := vidpid.FindStringSubmatch(path)
		if m == nil || strings.Contains(strings.ToUpper(path), "&MI_") {
			continue
		}
		ds = append(ds, Device{id(path), "USB " + m[1] + ":" + m[2]})
	}
	return sorted(ds), nil
}

var macProperty = regexp.MustCompile(`"(idVendor|idProduct|locationID)"\s*=\s*(0x[\da-fA-F]+|\d+)`)

func macUSB(raw string) ([]Device, error) {
	if !strings.Contains(raw, "+-o Root") || !strings.Contains(raw, "<class ") {
		return nil, errUnknown
	}
	var ds []Device
	for _, block := range strings.Split(raw, "+-o ")[1:] {
		if !strings.Contains(block, "<class ") {
			return nil, errUnknown
		}
		props := map[string]string{}
		for _, m := range macProperty.FindAllStringSubmatch(block, -1) {
			props[m[1]] = m[2]
		}
		if props["idVendor"] == "" && props["idProduct"] == "" && !strings.Contains(block, "IOUSBHostDevice") {
			continue
		}
		_, e1 := strconv.ParseUint(props["idVendor"], 0, 16)
		_, e2 := strconv.ParseUint(props["idProduct"], 0, 16)
		loc, e3 := strconv.ParseUint(props["locationID"], 0, 32)
		if e1 != nil || e2 != nil || e3 != nil {
			return nil, errUnknown
		}
		name := strings.SplitN(strings.SplitN(block, "@", 2)[0], " <", 2)[0]
		ds = append(ds, Device{id(strconv.FormatUint(loc, 10) + "/" + props["idVendor"] + "/" + props["idProduct"]), name})
	}
	return sorted(ds), nil
}

type endpoint struct{ key, name string }

var macList = regexp.MustCompile(`(?m)^\[\d+\] (.+) \(([^()]+)\)[^\n]*$`)
var uuid = regexp.MustCompile(`(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

func macPanels(raw string, all bool) []endpoint {
	var out []endpoint
	count := map[string]int{}
	rows := macList.FindAllStringSubmatch(raw, -1)
	for _, m := range rows {
		count[m[2]]++
	}
	for _, m := range rows {
		key := m[2]
		if count[key] != 1 || key == "-" || key == "(null)" {
			continue
		}
		if all {
			key = "serial=" + key
		} else if !uuid.MatchString(key) {
			continue
		}
		out = append(out, endpoint{key, m[1]})
	}
	return out
}

func linuxPanels(raw string) []endpoint {
	var out []endpoint
	active := false
	for _, line := range strings.Split(raw, "\n") {
		s := strings.TrimSpace(line)
		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			active = strings.HasPrefix(s, "Display ")
		}
		if active && strings.HasPrefix(s, "I2C bus:") {
			bus := strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(s, "I2C bus:")), "/dev/i2c-")
			if _, e := strconv.ParseUint(bus, 10, 16); e == nil {
				out = append(out, endpoint{bus, "I²C " + bus})
			}
		}
		if active && strings.HasPrefix(s, "Monitor:") && len(out) > 0 {
			parts := strings.Split(strings.TrimSpace(strings.TrimPrefix(s, "Monitor:")), ":")
			if len(parts) > 1 {
				out[len(out)-1].name = parts[1] + " · " + out[len(out)-1].name
			}
		}
	}
	return out
}

func linuxValue(raw string) (int, error) {
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) < 4 || f[0] != "VCP" || f[1] != "60" {
			continue
		}
		if (f[2] == "SNC" && len(f) == 4) || (f[2] == "CNC" && len(f) == 7) {
			s := strings.ToLower(f[len(f)-1])
			n, e := strconv.ParseUint(strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "x"), 16, 8)
			if e == nil && n > 0 {
				return int(n), nil
			}
		}
	}
	return 0, errUnknown
}
