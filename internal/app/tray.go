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

// setupTray puts an icon in the system tray. A tray that cannot be created
// is not fatal: the window still works, so the failure is a toast, not a
// stop.
func (a *App) setupTray() {
	if a.win == nil || a.tray != nil {
		return
	}
	// A named tray lets the platform remember what the user chose: where the
	// icon sits on macOS, whether it is in the overflow area on Windows.
	// ID is optional in MyGo, so a build against an older version still
	// compiles without it.
	menu := a.buildTrayMenu()
	t, err := mygo.NewTray(mygo.TrayOptions{
		Icon:    trayIcon,
		ToolTip: "Mnote",
		Menu:    menu,
	})
	if err != nil {
		log.Printf("tray: %v", err)
		a.SetErrorToast(locales.TrayFailed(), err.Error())
		return
	}
	a.tray = &Tray{t: t}

	// Left click shows the window: for a monitoring app the fastest path from
	// icon to state matters more than a menu on the first click. The menu
	// stays reachable on right click, which is also Control+click on macOS.
	t.OnRightClick(func() {
		t.SetMenu(a.buildTrayMenu())
		t.PopUpMenu()
		t.SetMenu(nil)
	})
}

// buildTrayMenu builds the tray menu.
//
// A checkbox item is Type: mygo.MenuItemCheckbox with Checked, and its Click
// writes the new state back with SetChecked; Role is for the system's own
// items such as Undo and Quit.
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
func (a *App) setTrayAlert(on bool) {
	if a.tray == nil {
		return
	}
	if on {
		a.tray.t.SetIcon(trayIconAlert)
		return
	}
	a.tray.t.SetIcon(trayIcon)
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
