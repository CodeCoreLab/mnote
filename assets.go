package main

import _ "embed"

// appIconPNG is the icon the About dialog shows. mygo build reads the same
// PNG to make the app's own icon, and resourcesExclude in mygo.json keeps it
// out of the app's resources, so the binary carries it instead of a file
// beside the app.
//
//go:embed resources/icon.png
var appIconPNG []byte

// trayIconPNG is the tray icon while nothing is wrong, and trayIconAlertPNG
// the one that shows a problem. Both are embedded for the same reason as the
// app icon: nothing beside the binary has to carry them.
//
//go:embed resources/tray-normal.png
var trayIconPNG []byte

//go:embed resources/tray-alert.png
var trayIconAlertPNG []byte
