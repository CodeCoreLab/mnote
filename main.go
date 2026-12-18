package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/CodeCoreLab/mnote/internal/app"
	"github.com/CodeCoreLab/mnote/internal/datadir"
	"github.com/CodeCoreLab/mnote/internal/settings"
	"github.com/CodeCoreLab/mnote/locales"
)

func main() {
	// The editor's live heap is small, and Go's default target of doubling
	// it buys nothing while a Metal drawable alone is tens of megabytes: a
	// lower target keeps the heap's high-water mark down (24 MB before it,
	// 14 MB after).
	debug.SetGCPercent(50)

	// One instance: on Windows and Linux, opening a file from the file
	// manager starts another process, which hands its command line to this
	// one and exits. macOS delivers the file to the running app itself.
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	// The tray icons are embedded here, in package main: go:embed reaches only
	// the directory its file is in, and the tray lives in internal/app.
	app.SetTrayIcons(trayIconPNG, trayIconAlertPNG)

	// A Windows copy that the installer did not put here keeps its data in
	// mnote-data beside the executable, so that the folder travels with it;
	// an installed copy, the other platforms and development builds keep
	// the user data folder mygo gives.
	dir, note := datadir.Resolve(mygo.IsDev())
	if dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			note = fmt.Sprintf("data dir %s: %v; using the user data folder", dir, err)
			dir = ""
		} else {
			// mygo keeps the window's state and the recent documents under
			// PathUserData too, so the whole data folder moves with it.
			mygo.App.SetPath(mygo.PathUserData, dir)
		}
	}
	if dir == "" {
		var err error
		dir, err = mygo.App.Path(mygo.PathUserData)
		if err != nil {
			log.Fatal(err)
		}
	}

	// The log carries what mygo says of the renderer, which a Windows build
	// without a console would lose, and what the app did with big files.
	logPath := app.SetupLogging(dir)
	if note != "" {
		log.Print(note)
	}

	s, err := settings.Load(dir)
	a := app.New(s, dir)
	defer a.StopStats()
	a.LogPath = logPath
	a.SetAppIcon(appIconPNG)
	app.SetVersion(mygo.App.Version())
	if err != nil {
		a.SetErrorToast(locales.LoadSettingsFailed(), err.Error())
		log.Printf("load settings: %v", err)
	}
	if logPath != "" {
		log.Printf("mnote %s %s/%s", app.Version, runtime.GOOS, runtime.GOARCH)
	}
	if err := settings.Ensure(dir, s); err != nil {
		a.SetErrorToast(locales.SaveSettingsFailed(), err.Error())
		log.Printf("initialize settings: %v", err)
	}
	if err := registerFonts(); err != nil {
		log.Printf("register fonts: %v", err)
		a.SetToast(locales.FontLoadFallback())
	}

	// Start in the saved appearance, before the window draws its first
	// frame.
	app.SetThemeSource(s.Theme)

	// Read before the window exists: whether the system started the app at
	// login decides whether that window shows at all. MyGo panics when this
	// is asked for before the app is ready, hence here.
	app.PrepareStartup()

	// Open files the system asks for, from Finder, Explorer or the command
	// line.
	mygo.App.OnOpenFile(a.HandleOpenFile)
	mygo.App.OnSecondInstance(a.HandleSecondInstance)
	mygo.App.OnBeforeQuit(a.BeforeQuit)

	mygo.App.WhenReady(func() {
		a.Prepare()
		mygo.App.SetLocale(s.Language)
		a.RestoreSession()
		opts := mygo.WindowOptions{
			Title:     "Mnote",
			Width:     1200,
			Height:    800,
			MinWidth:  800,
			MinHeight: 520,
			StateKey:  "main",
			Content: ui.View(func(c *ui.Context) {
				start := time.Now()
				a.View(c)
				app.NoteFrame(time.Since(start))
			}),
		}
		if runtime.GOOS == "darwin" {
			// The toolbar doubles as the title bar: the traffic lights float
			// over it, and the view keeps clear of them with
			// ui.Context.TitleBar. Pinning them 14 DIPs from the top centers
			// them in the 45 DIP toolbar of internal/app.
			opts.TitleBarStyle = mygo.TitleBarHidden
			opts.TrafficLightPosition = &mygo.Point{X: 20, Y: 14}
		} else if app.DrawsOwnMenuBar(runtime.GOOS) {
			// The window draws the application menu as its title bar, in a
			// band the system's minimize, maximize and close buttons share.
			opts.TitleBarStyle = mygo.TitleBarHidden
			opts.TitleBarHeight = app.MenuBarHeight
		}
		win := mygo.NewWindow(opts)
		if runtime.GOOS == "linux" {
			// GTK sets no window icon of its own, and mygo build's icon only
			// reaches the desktop entry: without this, the window manager
			// and the taskbar fall back to the generic application icon.
			if err := win.SetIcon(appIconWindowPNG); err != nil {
				log.Printf("window icon: %v", err)
			}
		}
		// The tray and the close-to-tray behaviour need the window: the first
		// puts an icon beside it, the second hides it when the user closes it.
		a.SetupTrayAndClose()
		// A login launch stays in the tray. WindowOptions has no Hidden field,
		// so the window is created and then hidden: it exists, ready for the
		// icon to bring back, without appearing over whatever the user is
		// doing. Hide, not HideMainWindow: the latter writes the session,
		// which would overwrite the scroll positions RestoreSession just read.
		if app.StartHidden() {
			win.Hide()
			a.MarkHidden()
		}
		a.Attach(win)
		a.OpenCommandLine(os.Args[1:])
		a.StartStats()
	})

	defer app.CleanupPreviewCache()
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
