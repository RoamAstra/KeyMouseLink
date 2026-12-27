package main

import (
	"os"
	"syscall"
	"unsafe"
)

var adv = system("advapi32")
var valueName, _ = syscall.UTF16PtrFromString("KeyMouseLinkCommunity")

func runKey(access uint32, create bool) (syscall.Handle, error) {
	path, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Run`)
	var k syscall.Handle
	e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, path, 0, access, &k)
	// A fresh user profile may not have a Run key yet. Only create
	// it when enabling the explicit login preference.
	if e == syscall.ERROR_FILE_NOT_FOUND && create {
		r, _, _ := adv.NewProc("RegCreateKeyExW").Call(
			syscall.HKEY_CURRENT_USER, uintptr(unsafe.Pointer(path)), 0, 0, 0,
			uintptr(access), 0, uintptr(unsafe.Pointer(&k)), 0)
		if r != 0 {
			return 0, syscall.Errno(r)
		}
		return k, nil
	}
	return k, e
}
func loginEnabled() bool {
	k, e := runKey(syscall.KEY_QUERY_VALUE, false)
	if e != nil {
		return false
	}
	defer syscall.RegCloseKey(k)
	var n uint32
	return syscall.RegQueryValueEx(k, valueName, nil, nil, nil, &n) == nil
}
func setLogin(on bool) error {
	k, e := runKey(syscall.KEY_SET_VALUE, on)
	if e != nil {
		return e
	}
	defer syscall.RegCloseKey(k)
	var r uintptr
	if on {
		path, e := os.Executable()
		if e != nil {
			return e
		}
		cmd, e := syscall.UTF16FromString(`"` + path + `" --background`)
		if e != nil || len(cmd) > 260 {
			return errUnknown
		}
		r, _, _ = adv.NewProc("RegSetValueExW").Call(uintptr(k), uintptr(unsafe.Pointer(valueName)), 0, syscall.REG_SZ, uintptr(unsafe.Pointer(&cmd[0])), uintptr(2*len(cmd)))
	} else {
		r, _, _ = adv.NewProc("RegDeleteValueW").Call(uintptr(k), uintptr(unsafe.Pointer(valueName)))
	}
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}
func openPage(url string) error {
	u, _ := syscall.UTF16PtrFromString(url)
	r, _, _ := system("shell32").NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(u)), 0, 0, 1)
	if r <= 32 {
		return errUnknown
	}
	return nil
}
