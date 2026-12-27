//go:build windows || linux

package main

import (
	"encoding/binary"
	"runtime"
	"time"

	"fyne.io/systray"
)

func trayIcon() []byte {
	png, _ := assets.ReadFile("ui/tray.png")
	if runtime.GOOS != "windows" {
		return png
	}
	// A single PNG image in a Windows ICONDIR.
	hdr := []byte{0, 0, 1, 0, 1, 0, 64, 64, 0, 0, 1, 0, 32, 0, 0, 0, 0, 0, 22, 0, 0, 0}
	binary.LittleEndian.PutUint32(hdr[14:18], uint32(len(png)))
	return append(hdr, png...)
}

func runTray(t trayController) {
	ctx := t.app.root
	if !trayAvailable() {
		<-ctx.Done()
		return
	}
	systray.Run(func() {
		systray.SetTitle("KeyMouseLink")
		systray.SetIcon(trayIcon())
		var items [menuSize]*systray.MenuItem
		shown := t.app.menu()
		for i, m := range shown {
			if i == pauseItem || i == settingsItem || i == quitItem {
				systray.AddSeparator()
			}
			if i == loginItem {
				items[i] = systray.AddMenuItemCheckbox(m.text, "", m.checked)
			} else {
				items[i] = systray.AddMenuItem(m.text, "")
			}
			if m.disabled {
				items[i].Disable()
			}
		}
		systray.SetTooltip(shown[statusItem].text)
		// Return from onReady so that DBus clients can immediately read the menu.
		go func() {
			ticker := time.NewTicker(500 * time.Millisecond)
			defer ticker.Stop()
			for {
				selected := -1
				select {
				case <-ctx.Done():
					systray.Quit()
					return
				case <-ticker.C:
				case <-systray.TrayOpenedCh:
				case <-items[pauseItem].ClickedCh:
					selected = pauseItem
				case <-items[localItem].ClickedCh:
					selected = localItem
				case <-items[otherItem].ClickedCh:
					selected = otherItem
				case <-items[settingsItem].ClickedCh:
					selected = settingsItem
				case <-items[checkItem].ClickedCh:
					selected = checkItem
				case <-items[loginItem].ClickedCh:
					selected = loginItem
				case <-items[quitItem].ClickedCh:
					selected = quitItem
				}
				if selected >= 0 {
					t.click(selected, shown[selected])
				}
				next := t.app.menu()
				for i, m := range next {
					item, old := items[i], shown[i]
					if old.text != m.text {
						item.SetTitle(m.text)
						if i == statusItem {
							systray.SetTooltip(m.text)
						}
					}
					if old.disabled != m.disabled {
						if m.disabled {
							item.Disable()
						} else {
							item.Enable()
						}
					}
					if old.checked != m.checked {
						if m.checked {
							item.Check()
						} else {
							item.Uncheck()
						}
					}
				}
				shown = next
			}
		}()
	}, nil)
}
