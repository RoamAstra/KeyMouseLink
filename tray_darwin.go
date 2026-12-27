package main

import (
	"log"
	"runtime"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func init() { runtime.LockOSThread() }

// AppKit must create the status item and dispatch all events on the main thread.
// Use native runtime bindings so the Apple silicon build needs no bundled GUI runtime.
func runTray(t trayController) {
	if _, e := purego.Dlopen("/System/Library/Frameworks/Cocoa.framework/Cocoa", purego.RTLD_GLOBAL|purego.RTLD_LAZY); e != nil {
		log.Print(e)
		<-t.app.root.Done()
		return
	}
	sel := objc.RegisterName
	class := func(name string) objc.ID { return objc.ID(objc.GetClass(name)) }
	str := func(s string) objc.ID { return class("NSString").Send(sel("stringWithUTF8String:"), s) }
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	app := class("NSApplication").Send(sel("sharedApplication"))
	app.Send(sel("setActivationPolicy:"), 1) // NSApplicationActivationPolicyAccessory
	bar := class("NSStatusBar").Send(sel("systemStatusBar"))
	status := bar.Send(sel("statusItemWithLength:"), -1.0)
	defer bar.Send(sel("removeStatusItem:"), status)
	button := status.Send(sel("button"))
	button.Send(sel("setTitle:"), str("⇄"))
	button.Send(sel("setToolTip:"), str("KeyMouseLink"))
	popup := class("NSMenu").Send(sel("new"))
	defer popup.Send(sel("release"))
	popup.Send(sel("setAutoenablesItems:"), false)
	var items [menuSize]objc.ID
	var shown menu
	refresh := func() {
		next := t.app.menu()
		for i, m := range next {
			if shown[i] == m {
				continue
			}
			items[i].Send(sel("setTitle:"), str(m.text))
			items[i].Send(sel("setEnabled:"), !m.disabled)
			mark := 0
			if m.checked {
				mark = 1
			}
			items[i].Send(sel("setState:"), mark)
		}
		shown = next
	}
	clicked := sel("activateItem:")
	tick := sel("updateMenu:")
	delegate, err := objc.RegisterClass("KMLCommunityMenu", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: clicked, Fn: func(_ objc.ID, _ objc.SEL, sender objc.ID) {
			i := int(sender.Send(sel("tag")))
			if i >= 0 && i < menuSize {
				t.click(i, shown[i])
			}
			refresh()
		}},
		{Cmd: sel("menuWillOpen:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) { refresh() }},
		{Cmd: tick, Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
			if t.app.root.Err() == nil {
				refresh()
				return
			}
			app.Send(sel("stop:"), objc.ID(0))
			// Wake AppKit even when the exit request came from the settings page.
			type point struct{ X, Y float64 }
			event := class("NSEvent").Send(sel("otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:"), 15, point{}, 0, 0.0, 0, objc.ID(0), 0, 0, 0)
			if event != 0 {
				app.Send(sel("postEvent:atStart:"), event, true)
			}
		}},
	})
	if err != nil {
		log.Print(err)
		<-t.app.root.Done()
		return
	}
	target := objc.ID(delegate).Send(sel("new"))
	defer target.Send(sel("release"))
	popup.Send(sel("setDelegate:"), target)
	for i := range items {
		if i == pauseItem || i == settingsItem || i == quitItem {
			popup.Send(sel("addItem:"), class("NSMenuItem").Send(sel("separatorItem")))
		}
		item := popup.Send(sel("addItemWithTitle:action:keyEquivalent:"), str(""), clicked, str(""))
		item.Send(sel("setTag:"), i)
		item.Send(sel("setTarget:"), target)
		items[i] = item
	}
	refresh()
	status.Send(sel("setMenu:"), popup)
	timer := class("NSTimer").Send(sel("scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:"), 0.5, target, tick, objc.ID(0), true)
	defer timer.Send(sel("invalidate"))
	app.Send(sel("run"))
}
