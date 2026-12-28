package main

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const tool = "ddcutil"

var devicePath = regexp.MustCompile(`^[0-9]+-[0-9]+(\.[0-9]+)*$`)

var usbField = regexp.MustCompile(`^[[:xdigit:]]{4}$`)

func (n *native) Devices(ctx context.Context) ([]Device, error) {
	return linuxDevices("/sys/bus/usb/devices")
}
func linuxDevices(root string) ([]Device, error) {
	files, e := os.ReadDir(root)
	if e != nil || len(files) == 0 {
		return nil, errUnknown
	}
	var ds []Device
	for _, f := range files {
		port := f.Name()
		if !devicePath.MatchString(port) {
			continue
		}
		read := func(name string) string {
			b, _ := os.ReadFile(filepath.Join(root, port, name))
			return strings.TrimSpace(string(b))
		}
		v, p := read("idVendor"), read("idProduct")
		if !usbField.MatchString(v) || !usbField.MatchString(p) {
			return nil, errUnknown
		}
		name := strings.TrimSpace(read("product") + " " + v + ":" + p)
		serial, err := os.ReadFile(filepath.Join(root, port, "serial"))
		if err != nil && !os.IsNotExist(err) {
			return nil, errUnknown
		}
		// A missing serial attribute is normal, a disappearing sysfs node is not.
		if _, err := os.Stat(filepath.Join(root, port)); err != nil {
			return nil, errUnknown
		}
		ds = append(ds, usbDevice(port+"/"+v+":"+p, name, "linux/"+strings.ToLower(v+":"+p), string(serial)))
	}
	return sorted(ds), nil
}
func detect(ctx context.Context) ([]endpoint, error) {
	raw, e := helper(ctx, "detect", "--brief")
	return linuxPanels(raw), e
}

// Bind bus numbers to EDID. Refuse a stale bus after a hotplug.
func identity(p endpoint) string {
	paths, _ := filepath.Glob("/sys/class/drm/card*-*/ddc")
	for _, path := range paths {
		dst, e := filepath.EvalSymlinks(path)
		if e == nil && filepath.Base(dst) == "i2c-"+p.key {
			b, e := os.ReadFile(filepath.Join(filepath.Dir(path), "edid"))
			if e != nil || len(b) < 128 {
				return ""
			}
			return id(p.key + "/" + string(b))
		}
	}
	return ""
}
func capabilities(ctx context.Context, bus string) []int {
	raw, e := helper(ctx, "--bus", bus, "capabilities", "--terse")
	if e != nil {
		return nil
	}
	return sources(raw)
}
func readSource(ctx context.Context, bus string) (int, error) {
	raw, e := helper(ctx, "--bus", bus, "getvcp", "60", "--terse")
	if e != nil {
		return 0, e
	}
	return linuxValue(raw)
}
func writeSource(ctx context.Context, bus, value string) error {
	_, e := helper(ctx, "--bus", bus, "setvcp", "60", value, "--noverify", "--maxtries", "1,3,3")
	return e
}
