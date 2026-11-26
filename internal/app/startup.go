package app

import "github.com/egoist/mygo"

// openedAtLogin says whether this launch is the one the system made at login,
// which decides whether the first window shows.
var openedAtLogin bool

// PrepareStartup reads what the launch needs before the window is created.
// It must run from WhenReady: MyGo panics when these calls are made before
// App.Run.
func PrepareStartup() {
	openedAtLogin = mygo.App.WasOpenedAtLogin()
}

// StartHidden reports whether the window should start hidden, which it does
// when the system started the app at login: the icon in the tray is the way
// back in, and a window nobody asked for would be in the way.
func StartHidden() bool { return openedAtLogin }
