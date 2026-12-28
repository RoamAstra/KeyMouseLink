package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSysfs(t *testing.T) {
	root := t.TempDir()
	if _, e := linuxDevices(root); e == nil {
		t.Fatal()
	}
	dir := filepath.Join(root, "1-2.4")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := linuxDevices(root); e == nil {
		t.Fatal()
	}
	for name, val := range map[string]string{"idVendor": "abcd", "idProduct": "1234", "product": "Test"} {
		if e := os.WriteFile(filepath.Join(dir, name), []byte(val+"\n"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	ds, e := linuxDevices(root)
	if len(ds) != 1 || e != nil || ds[0].Name != "Test abcd:1234" {
		t.Fatal(ds, e)
	}
	if e := os.WriteFile(filepath.Join(dir, "idVendor"), []byte("????"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := linuxDevices(root); e == nil {
		t.Fatal("malformed IDs cannot mean removal")
	}
}
func TestLoginIsolated(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if loginEnabled() || setLogin(true) != nil || !loginEnabled() {
		t.Fatal()
	}
	path, _ := loginPath()
	b, e := os.ReadFile(path)
	if e != nil || !strings.Contains(string(b), "--background") {
		t.Fatal(e)
	}
	if setLogin(false) != nil || loginEnabled() {
		t.Fatal()
	}
}

func TestLinuxMove(t *testing.T) {
	for _, serial := range []string{"unit-seven", ""} {
		t.Run("serial-"+serial, func(t *testing.T) {
			root := t.TempDir()
			first := filepath.Join(root, "2-4.1")
			second := filepath.Join(root, "4-5")
			for _, name := range []string{"usb2", "2-4.1:1.0", "2-4.1:1.1", "2-4.1"} {
				if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
					t.Fatal(err)
				}
			}
			fields := map[string]string{"idVendor": "a1b2", "idProduct": "c3d4"}
			if serial != "" {
				fields["serial"] = serial
			}
			for name, val := range fields {
				if err := os.WriteFile(filepath.Join(first, name), []byte(val+"\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			before, err := linuxDevices(root)
			if err != nil || len(before) != 1 || before[0].ID != id("2-4.1/a1b2:c3d4") {
				t.Fatal(before, err)
			}
			a, r := usbFixture(t, before)
			learnUSB(t, a, r, before)
			if err = os.Rename(first, second); err != nil {
				t.Fatal(err)
			}
			after, err := linuxDevices(root)
			if err != nil || len(after) != 1 {
				t.Fatal(after, err)
			}
			r.ds = after
			a = usbController(t, r, a.file)
			sample(a, after, nil, 6)
			if serial == "" {
				if a.USBNotice != "usbMoved" || a.USBSuggestion != after[0].ID {
					t.Fatal(a.State)
				}
				bindUSB(t, a, after[0].ID)
			}
			if !a.Attached || a.Config.USB != after[0].ID || a.Config.Active == false {
				t.Fatal(a.State)
			}
			roundTripUSB(t, a, r, after, nil)
			if serial != "" {
				if err = os.Rename(filepath.Join(second, "serial"), filepath.Join(second, "was-serial")); err != nil {
					t.Fatal(err)
				}
			}
			if err = os.Mkdir(filepath.Join(second, "serial"), 0700); err != nil {
				t.Fatal(err)
			}
			if _, err = linuxDevices(root); err == nil {
				t.Fatal("serial read failure must not resemble removal")
			}
		})
	}
}
