package app

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/CodeCoreLab/mnote/locales"
)

// winVisible reports whether the window is on screen. MyGo has no query for
// it, so the app keeps the answer: a window it hid is hidden until it shows
// it again. A window the user minimized is still shown as far as this goes,
// which is what the tray's click acts on.
func (a *App) winVisible() bool { return !a.winHidden }

// MarkHidden records that the window has been hidden, for a caller that hid
// it itself: the launch that starts in the tray hides the window it created
// without writing the session RestoreSession has just read.
func (a *App) MarkHidden() { a.winHidden = true }

// ShowMainWindow shows the window and brings it to the front, from the tray
// or from a second instance.
func (a *App) ShowMainWindow() {
	if a.win == nil {
		return
	}
	a.win.Show()
	a.win.Restore()
	a.win.Focus()
	a.winHidden = false
}

// HideMainWindow puts the window in the tray without quitting: the session is
// written first, so the next launch restores the layout the user left.
//
// The session is written even when there is no window to hide. The intent is
// what the session records, and a test builds the app without one.
func (a *App) HideMainWindow() {
	a.saveSession()
	a.winHidden = true
	if a.win == nil {
		return
	}
	a.win.Hide()
}

// TogglePause turns the background work on or off, from the tray menu.
func (a *App) TogglePause() {
	a.paused = !a.paused
	a.refreshTrayMenu()
	a.setTrayTooltip(a.pauseLabel())
	a.onPauseChanged()
}

func (a *App) pauseLabel() string {
	if a.paused {
		return locales.ResumeMonitoring()
	}
	return locales.PauseMonitoring()
}

// ToggleOpenAtLogin turns starting at login on or off. A write that fails, or
// that does not take effect, is told rather than swallowed: a Run entry that
// security software removed leaves the setting on while nothing starts.
func (a *App) ToggleOpenAtLogin() {
	want := !mygo.App.OpenAtLogin()
	if err := mygo.App.SetOpenAtLogin(want); err != nil {
		log.Printf("set open at login: %v", err)
		a.SetErrorToast(locales.OpenAtLoginFailed(), err.Error())
		a.refreshTrayMenu()
		return
	}
	if got := mygo.App.OpenAtLogin(); got != want {
		log.Printf("open at login: want %v, got %v", want, got)
		a.SetErrorToast(locales.OpenAtLoginFailed(), locales.OpenAtLoginNotApplied())
	}
	a.refreshTrayMenu()
}

// QuitForReal quits as the tray's item does: the quit is marked so closing the
// window no longer hides it, and BeforeQuit still writes what must survive.
func (a *App) QuitForReal() {
	a.quitting = true
	a.destroyTray()
	mygo.App.Quit()
}

// QuitCanceled clears the quitting mark when a quit that started was refused,
// by a close prompt the user cancelled or by a window that would not close.
//
// Without it the app would go on running marked as quitting, and the next
// close of the window would quit instead of hiding it into the tray. MyGo
// names this exact mistake in its guide to the quit events.
func (a *App) QuitCanceled() {
	if a.sessionEnding {
		// A session end cannot be refused; nothing to take back.
		return
	}
	if !a.quitting {
		return
	}
	a.quitting = false
	// The quit took the icon away before it was refused: put it back.
	if a.tray == nil {
		a.setupTray()
	}
}

// OpenLogFile shows the diagnostic log in a tab, as the View menu does.
func (a *App) OpenLogFile() {
	if a.LogPath == "" {
		a.SetToast(locales.LogDisabled())
		return
	}
	a.OpenPaths([]string{a.LogPath})
}

// SetupTrayAndClose installs the tray icon, the quit listeners and the
// close-to-tray behaviour. Call it once the window exists, after Attach, and
// after SetTrayIcons.
func (a *App) SetupTrayAndClose() {
	a.setupCloseToTray()
	// A quit refused after it started must clear the mark BeforeQuit set, or
	// the app runs on believing it is quitting.
	mygo.App.OnQuitCanceled(a.QuitCanceled)
	a.setupTray()
}

// setupCloseToTray makes closing the window keep the app in the tray, when
// the setting says so. Without the listener a last window closes and the app
// quits; with it the window hides and the app stays.
func (a *App) setupCloseToTray() {
	mygo.App.OnWindowAllClosed(func() {
		// A quit the user asked for, or the system ending the session, is not
		// something to keep alive.
		if a.quitting || a.sessionEnding || !a.Settings.CloseToTray {
			mygo.App.Quit()
			return
		}
		a.HideMainWindow()
	})
}

// onPauseChanged is where pausing does its work. The tray only flips the
// flag; an app that samples in the background stops on it and resumes when it
// clears. A build without background work has nothing to do here.
func (a *App) onPauseChanged() {}
