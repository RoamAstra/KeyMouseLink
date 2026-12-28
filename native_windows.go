package main

import (
	"context"
	"fmt"
	"path/filepath"
	"syscall"
	"unsafe"
)

type native struct{}

func system(name string) *syscall.LazyDLL {
	var buf [260]uint16
	n, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&buf[0])), 260)
	if n == 0 || n >= 260 {
		panic("System32")
	}
	return syscall.NewLazyDLL(filepath.Join(syscall.UTF16ToString(buf[:]), name+".dll"))
}

var cfg = system("cfgmgr32")
var dx = system("dxva2")
var user = system("user32")

func (n *native) Devices(ctx context.Context) ([]Device, error) {
	lines, err := windowsIDs(0x101) // PRESENT | ENUMERATOR
	if err != nil {
		return nil, err
	}
	return windowsUSB(lines)
}

// For a legacy config only, look up its exact hash among installed instances.
// A disconnected instance supplies a model hint, never presence.
func (n *native) legacyUSB(key string) usbIdentity {
	lines, err := windowsIDs(0x1) // ENUMERATOR, including non-present instances
	if err != nil {
		return usbIdentity{}
	}
	return windowsLegacyIdentity(lines, key)
}

func windowsIDs(flags uintptr) ([]string, error) {
	usb, _ := syscall.UTF16PtrFromString("USB")
	var size uint32
	r, _, _ := cfg.NewProc("CM_Get_Device_ID_List_SizeW").Call(uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(usb)), flags)
	if r != 0 || size < 2 || size > 16<<20 {
		return nil, errUnknown
	}
	buf := make([]uint16, size)
	r, _, _ = cfg.NewProc("CM_Get_Device_ID_ListW").Call(uintptr(unsafe.Pointer(usb)), uintptr(unsafe.Pointer(&buf[0])), uintptr(size), flags)
	if r != 0 {
		return nil, errUnknown
	}
	var lines []string
	start := 0
	for i, c := range buf {
		if c != 0 {
			continue
		}
		if i == start {
			break
		}
		lines = append(lines, syscall.UTF16ToString(buf[start:i]))
		start = i + 1
	}
	if start >= len(buf) || buf[start] != 0 {
		return nil, errUnknown
	}
	return lines, nil
}

type monitorInfo struct {
	Size  uint32
	Rects [8]int32
	Flags uint32
	Name  [32]uint16
}
type displayDevice struct {
	Size        uint32
	Name        [32]uint16
	Description [128]uint16
	State       uint32
	ID, Key     [128]uint16
}
type physical struct {
	Handle      uintptr
	Description [128]uint16
}
type monitor struct {
	handle uintptr
	device string
}

var enumerated []monitor

// EnumDisplayMonitors invokes this synchronously inside the single DDC queue.
var callback = syscall.NewCallback(func(handle, dc, rect, data uintptr) uintptr {
	var info monitorInfo
	info.Size = uint32(unsafe.Sizeof(info))
	ok, _, _ := user.NewProc("GetMonitorInfoW").Call(handle, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 1
	}
	var dev displayDevice
	dev.Size = uint32(unsafe.Sizeof(dev))
	ok, _, _ = user.NewProc("EnumDisplayDevicesW").Call(uintptr(unsafe.Pointer(&info.Name[0])), 0, uintptr(unsafe.Pointer(&dev)), 1)
	name := syscall.UTF16ToString(dev.ID[:])
	if ok != 0 && name != "" {
		enumerated = append(enumerated, monitor{handle, name})
	}
	return 1
})

func each(ctx context.Context, visit func(string, string, uintptr) bool) error {
	enumerated = nil
	r, _, _ := user.NewProc("EnumDisplayMonitors").Call(0, 0, callback, 0)
	if r == 0 {
		return errUnknown
	}
	for _, m := range enumerated {
		if e := ctx.Err(); e != nil {
			return e
		}
		var count uint32
		r, _, _ = dx.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR").Call(m.handle, uintptr(unsafe.Pointer(&count)))
		// Cloned panels cannot be safely identified by an ordinal.
		if r == 0 || count != 1 {
			continue
		}
		var p physical
		r, _, _ = dx.NewProc("GetPhysicalMonitorsFromHMONITOR").Call(m.handle, 1, uintptr(unsafe.Pointer(&p)))
		if r == 0 {
			continue
		}
		name := syscall.UTF16ToString(p.Description[:])
		if name == "" {
			name = fmt.Sprintf("Display %d", len(enumerated))
		}
		done := visit(id(m.device), name, p.Handle)
		dx.NewProc("DestroyPhysicalMonitor").Call(p.Handle)
		if done {
			return nil
		}
	}
	return errUnknown
}
func get(h uintptr) (int, error) {
	var cur, max uint32
	ok, _, _ := dx.NewProc("GetVCPFeatureAndVCPFeatureReply").Call(h, 0x60, 0, uintptr(unsafe.Pointer(&cur)), uintptr(unsafe.Pointer(&max)))
	if ok == 0 || !validCode(int(cur)) {
		return 0, errUnknown
	}
	return int(cur), nil
}
func caps(h uintptr) []int {
	var size uint32
	ok, _, _ := dx.NewProc("GetCapabilitiesStringLength").Call(h, uintptr(unsafe.Pointer(&size)))
	if ok == 0 || size == 0 || size > 65536 {
		return nil
	}
	b := make([]byte, size)
	ok, _, _ = dx.NewProc("CapabilitiesRequestAndCapabilitiesReply").Call(h, uintptr(unsafe.Pointer(&b[0])), uintptr(size))
	if ok == 0 {
		return nil
	}
	return sources(string(b))
}
func (n *native) Displays(ctx context.Context) ([]Display, error) {
	var out []Display
	err := each(ctx, func(key, name string, h uintptr) bool {
		current, _ := get(h)
		out = append(out, Display{key, name, current, caps(h)})
		return false
	})
	if len(out) == 0 {
		return nil, err
	}
	return out, nil
}
func (n *native) Read(ctx context.Context, key string) (int, error) {
	var val int
	e := each(ctx, func(k, _ string, h uintptr) bool {
		if k != key || ctx.Err() != nil {
			return false
		}
		val, _ = get(h)
		return true
	})
	if val == 0 {
		return 0, errUnknown
	}
	return val, e
}
func (n *native) Write(ctx context.Context, key string, value int) error {
	return each(ctx, func(k, _ string, h uintptr) bool {
		if key != k || ctx.Err() != nil || !validCode(value) {
			return false
		}
		r, _, _ := dx.NewProc("SetVCPFeature").Call(h, 0x60, uintptr(value))
		return r != 0
	})
}
