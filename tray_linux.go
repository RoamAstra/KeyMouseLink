package main

import (
	"github.com/godbus/dbus/v5"
	"os"
)

func trayAvailable() bool {
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" && os.Getenv("XDG_RUNTIME_DIR") == "" {
		return false
	}
	_, err := dbus.SessionBus()
	return err == nil
}
