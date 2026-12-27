package main

import (
	"reflect"
	"testing"
)

func TestWindowsAndCaps(t *testing.T) {
	ds, e := windowsUSB([]string{`USB\VID_0123&PID_3210\sample`, `USB\VID_0123&PID_3210&MI_00\child`, `USB\ROOT_HUB30\root`})
	if e != nil || len(ds) != 1 || ds[0].Name != "USB 0123:3210" {
		t.Fatal(ds, e)
	}
	if _, err := windowsUSB(nil); err == nil {
		t.Fatal()
	}
	for _, s := range []string{"(vcp(10 60(0F 11) 70))", "60(0f 11 )", "vcp(12(00)60 (0F 11))"} {
		if !reflect.DeepEqual(sources(s), []int{15, 17}) {
			t.Fatal(s)
		}
	}
	if len(sources("160(11)")) != 0 {
		t.Fatal()
	}
}
func TestMacFormats(t *testing.T) {
	raw := `+-o Root  <class IORegistryEntry>
 +-o AppleUSBXHCI@0 <class AppleUSBXHCI>
    "locationID" = 0
  +-o Keyboard@10000  <class IOUSBHostDevice>
    "idVendor" = 1234
    "idProduct" = 4567
    "locationID" = 65536`
	ds, e := macUSB(raw)
	if e != nil || len(ds) != 1 || ds[0].Name != "Keyboard" {
		t.Fatal(ds, e)
	}
	if _, err := macUSB(raw[:len(raw)-6]); err == nil {
		t.Fatal()
	}
	panels := macPanels("[1] Screen (ABC) - no matching macOS display\n[2] Other (-)", true)
	if !reflect.DeepEqual(panels, []endpoint{{"serial=ABC", "Screen"}}) {
		t.Fatal(panels)
	}
	if len(macPanels("[1] Screen (XYZ)\n[2] Screen (XYZ)", true)) != 0 {
		t.Fatal()
	}
	if len(macPanels("[1] Panel (00000000-0000-0000-0000-000000000001)", false)) != 1 {
		t.Fatal()
	}
}
func TestLinuxFormats(t *testing.T) {
	raw := "Display 1\n   I2C bus:  /dev/i2c-6\n   Monitor:  DEF:Panel:serial\n\nInvalid display\n   I2C bus: /dev/i2c-9"
	if p := linuxPanels(raw); !reflect.DeepEqual(p, []endpoint{{"6", "Panel · I²C 6"}}) {
		t.Fatal(p)
	}
	for s, want := range map[string]int{"VCP 60 SNC x11": 17, "VCP 60 CNC x00 x00 x00 x0f": 15, "VCP 10 SNC x11": 0, "VCP 60 ERR": 0, "": 0} {
		if n, e := linuxValue(s); n != want || (e == nil) != (want > 0) {
			t.Fatal(s, n, e)
		}
	}
}
