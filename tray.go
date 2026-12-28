package main

import (
	"fmt"
	"os"
	"path/filepath"
)

type trayItem struct {
	text, op          string
	disabled, checked bool
}

const (
	statusItem = iota
	pauseItem
	localItem
	otherItem
	settingsItem
	checkItem
	loginItem
	quitItem
	menuSize
)

type menu [menuSize]trayItem

type trayController struct {
	app  *Controller
	open func(check bool) error
	quit func()
}

func portName(n int) string {
	if name := map[int]string{1: "VGA", 3: "DVI 1", 4: "DVI 2", 15: "DP 1", 16: "DP 2", 17: "HDMI 1", 18: "HDMI 2", 27: "USB-C"}[n]; name != "" {
		return name
	}
	if n == 0 {
		return "—"
	}
	return fmt.Sprintf("0x%02X", n)
}

func (a *Controller) menu() menu {
	a.Lock()
	defer a.Unlock()
	tr := func(zh, en string) string {
		if a.Language == "en" {
			return en
		}
		return zh
	}
	c := a.Config
	ready := c.valid()
	checking := a.Check.running()
	learning := a.Phase != ""
	locked := !ready || checking || learning
	state := tr("已暂停", "Paused")
	toggle, op := tr("恢复联动", "Resume"), "resume"
	if c.Active {
		state = tr("联动运行中", "Active")
		toggle, op = tr("暂停联动", "Pause"), "pause"
	}
	switch {
	case checking:
		state = tr("双向自检中", "Testing")
		toggle, op = tr("停止自检", "Stop test"), "pause"
	case learning:
		state = tr("正在学习", "Learning")
		toggle, op = tr("取消学习", "Cancel learning"), "cancel"
	case !ready:
		state = tr("待配置", "Setup required")
	case a.Busy:
		state = tr("正在切换", "Switching")
	case a.USBError:
		state = tr("USB 状态未知", "USB unavailable")
	case a.USBNotice == "usbAmbiguous":
		state = tr("多个同型号设备，请检查配置", "Multiple devices · check settings")
	case a.USBNotice != "":
		state = tr("请在配置中核对 USB", "Check USB in settings")
	case a.ScanError != "" || a.Status == "unreadable" || a.Status == "uncertain" || a.Status == "mismatch" || a.Status == "missing":
		state = tr("请检查显示器", "Check display")
	}
	if a.Demo {
		state = tr("演示 · ", "Demo · ") + state
	}
	return menu{
		{text: "KeyMouseLink · " + state, disabled: true},
		{text: toggle, op: op, disabled: !ready && !learning},
		{text: tr("切至本机", "Switch here") + " · " + portName(c.Local), op: "local", disabled: locked || a.Scanning || (a.Busy && a.Target == c.Local)},
		{text: tr("切至另一台", "Switch away") + " · " + portName(c.Other), op: "other", disabled: locked || a.Scanning || (a.Busy && a.Target == c.Other)},
		{text: tr("配置…", "Settings…"), op: "settings"},
		{text: tr("双向自检…", "Test both ways…"), op: "check", disabled: !ready || learning},
		{text: tr("登录时启动", "Start at login"), op: "login", checked: a.Login, disabled: a.Demo},
		{text: tr("退出", "Quit"), op: "quit"},
	}
}

// Ignore stale clicks if the controller changed while the menu was open.
func (t trayController) click(index int, shown trayItem) {
	if shown.disabled || t.app.menu()[index] != shown {
		return
	}
	if shown.op == "settings" || shown.op == "check" {
		if t.open(shown.op == "check") != nil {
			t.app.menuError("openError")
		}
		return
	}
	if err := t.app.action(Action{Op: shown.op, Value: !shown.checked}); err != "" {
		t.app.menuError(err)
		_ = t.open(false)
		return
	}
	if shown.op == "quit" {
		t.quit()
	}
}

func (a *Controller) menuError(code string) {
	a.Lock()
	defer a.Unlock()
	a.Status = code
}

func (a *Controller) setLanguage(lang string) string {
	if lang != "zh" && lang != "en" {
		return "invalid"
	}
	if !a.Demo && atomicFile(filepath.Join(filepath.Dir(a.file), "language"), []byte(lang)) != nil {
		return "saveError"
	}
	a.Language = lang
	return ""
}
func (a *Controller) loadLanguage() {
	b, _ := os.ReadFile(filepath.Join(filepath.Dir(a.file), "language"))
	if string(b) == "en" || string(b) == "zh" {
		a.Language = string(b)
	}
}
