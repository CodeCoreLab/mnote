package app

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/CodeCoreLab/mnote/locales"
)

// Tray is the app's icon and menu in the system tray. It is created once the
// window exists and removed before the app quits; it takes no part in a
// frame, so its menu is rebuilt rather than redrawn.
type Tray struct {
	t *mygo.Tray
}

// The tray icons, set by main from the PNGs it embeds: the app package cannot
// embed them itself, as go:embed only reaches the directory a file is in.
var (
	trayIcon      []byte
	trayIconAlert []byte
)

// SetTrayIcons gives the tray its two icons: the one shown while nothing is
// wrong, and the one that marks a problem. Call it before the app is ready.
func SetTrayIcons(normal, alert []byte) {
	trayIcon, trayIconAlert = normal, alert
}

// setupTray puts an icon in the system tray. A tray that cannot be created is
// not fatal: the window still works, so the failure is a toast, not a stop.
func (a *App) setupTray() {
	if a.win == nil || a.tray != nil || len(trayIcon) == 0 {
		return
	}
	// No menu in the options: left click then reaches OnClick, which shows the
	// window, and the menu opens on right click instead. For an editor whose
	// window is the point, that saves a step on the common gesture.
	//
	// ID names the icon across launches: on macOS the menu bar item returns to
	// where the user dragged it, and on Windows the icon keeps whether the user
	// put it on the taskbar or in the overflow area.
	t, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "mnote-tray",
		Icon:    trayIcon,
		ToolTip: "Mnote",
	})
	if err != nil {
		log.Printf("tray: %v", err)
		a.SetErrorToast(locales.TrayFailed(), err.Error())
		return
	}
	a.tray = &Tray{t: t}

	t.OnClick(func() {
		if a.win == nil {
			return
		}
		// Clicking the icon acts on the window in front of the user: a hidden
		// window comes back, and a visible one goes away.
		if a.winVisible() {
			a.HideMainWindow()
			return
		}
		a.ShowMainWindow()
	})
	t.OnRightClick(func() {
		t.SetMenu(a.buildTrayMenu())
		t.PopUpMenu()
		// Cleared once the menu closes, so a later left click reaches OnClick
		// again instead of showing the menu.
		t.SetMenu(nil)
	})
}

// buildTrayMenu builds the tray menu.
//
// A checkbox item is Type: mygo.MenuItemCheckbox with Checked, and its Click
// writes the new state back with SetChecked; Role is for the system's own
// items such as Quit.
func (a *App) buildTrayMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: locales.ShowMainWindow(),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.ShowMainWindow() },
		},
		{
			Label: a.pauseLabel(),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.TogglePause() },
		},
		mygo.Separator(),
		{
			Label:   locales.OpenAtLogin(),
			Type:    mygo.MenuItemCheckbox,
			Checked: mygo.App.OpenAtLogin(),
			Click: func(it *mygo.MenuItem, _ *mygo.Window) {
				a.ToggleOpenAtLogin()
				// The menu reads its state when it opens, so this covers the
				// menu that is open now; a later one reads OpenAtLogin again.
				it.SetChecked(mygo.App.OpenAtLogin())
			},
		},
		{
			Label: locales.ShowLog(),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.OpenLogFile() },
		},
		mygo.Separator(),
		{
			// A Role item: its label and shortcut come from the system, in the
			// user's language, as the app menu's Quit does.
			Role: mygo.RoleQuit,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.QuitForReal()
			},
		},
	})
}

// refreshTrayMenu rebuilds the menu so the next opening shows the state the
// app is in now.
func (a *App) refreshTrayMenu() {
	if a.tray == nil {
		return
	}
	a.tray.t.SetMenu(a.buildTrayMenu())
}

// setTrayTooltip sets the text the platform shows as the pointer rests on
// the icon.
func (a *App) setTrayTooltip(s string) {
	if a.tray == nil {
		return
	}
	a.tray.t.SetToolTip("Mnote · " + s)
}

// setTrayAlert switches between the normal and the alert icon, so a problem
// shows without the window being open.
//
// The second argument of SetIcon is whether the icon is a template: a template
// is drawn in one colour and the system tints it for a light or a dark bar,
// which would erase the difference between these two. They are not templates,
// so their colours survive.
func (a *App) setTrayAlert(on bool) {
	if a.tray == nil {
		return
	}
	icon := trayIcon
	if on && len(trayIconAlert) > 0 {
		icon = trayIconAlert
	}
	if err := a.tray.t.SetIcon(icon, false); err != nil {
		log.Printf("tray icon: %v", err)
	}
}

// destroyTray removes the icon, so no ghost is left behind once the process
// is gone.
func (a *App) destroyTray() {
	if a.tray == nil {
		return
	}
	a.tray.t.Destroy()
	a.tray = nil
}
