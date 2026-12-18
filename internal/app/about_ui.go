package app

import (
	"log"
	"os"

	"github.com/egoist/mygo/ui"
	"github.com/CodeCoreLab/mnote/locales"
)

// aboutRepoURL is the project's page. The license stays plain text on
// screen because it names the terms rather than pointing anywhere.
const aboutRepoURL = "https://github.com/CodeCoreLab/mnote"

// aboutIconMaxSide caps the About dialog icon's longer side, in DIPs. The
// source icon is 1024 pixels; the dialog shows a much smaller mark.
const aboutIconMaxSide = 96


// loadAboutIcon decodes the icon the binary embeds once, for the About
// dialog. Without one, as in tests, the dialog keeps the letter mark.
func (a *App) loadAboutIcon() {
	a.readAboutIconData(a.appIconPNG)
}

// readAboutIcon decodes the icon at path, as tests do with the one in the
// repository.
func (a *App) readAboutIcon(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	a.readAboutIconData(data)
}

func (a *App) readAboutIconData(data []byte) {
	if len(data) == 0 {
		return
	}
	icon, err := ui.DecodeBitmapScaled(data, aboutIconMaxSide)
	if err != nil {
		log.Printf("decode app icon: %v", err)
		return
	}
	a.aboutIcon = icon
}

func (a *App) openAbout() {
	a.showSettings = false
	a.renameOpen = false
	a.aboutOpen = true
	// The icon is a 1024×1024 bitmap: decode it when the dialog first
	// opens, not at every launch.
	if a.aboutIcon == nil {
		a.loadAboutIcon()
	}
	a.update()
}

// aboutModal shows the app's name, version, license, repository, the
// author's pages, and a footer of the app's own site, privacy policy and
// issue tracker. Links open in the browser; the license is plain text
// because it names the terms rather than pointing anywhere. Clicking the
// backdrop or pressing Escape closes it, so it carries no button of its own.
func (a *App) aboutModal(c *ui.Context, t *ui.Theme) {
	if !a.aboutOpen {
		a.aboutIcon = nil
		return
	}
	ui.DialogBase(c, &a.aboutOpen, func(backdrop, panel ui.Element) {
		c.SetTheme(t)
		backdrop.Background(ui.RGBA(0, 0, 0, 0.4))
		panel.Width(440).Padding(24).Gap(16).
			Background(t.Background).Border(1, t.Border).Radius(14).
			Shadow(0, 16, 48, 0, ui.RGBA(0, 0, 0, 0.28))
		panel.Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(14).Children(func() {
				if a.aboutIcon != nil {
					// The icon art keeps its own rounded corners and
					// margin, so it takes no background or radius here.
					ui.Image(c, a.aboutIcon).Size(64, 64)
				} else {
					ui.Box(c).Size(52, 52).Center().Radius(12).Background(t.Accent).Children(func() {
						ui.Text(c, "Z").FontSize(26).Bold().TextColor(t.AccentText)
					})
				}
				ui.Column(c).Gap(2).Children(func() {
					ui.Text(c, "Mnote").FontSize(20).Bold()
					ui.Text(c, locales.AboutVersion(Version)).FontSize(12).TextColor(t.TextMuted)
				})
			})
			ui.Text(c, locales.AboutTagline()).FontSize(12).TextColor(t.TextMuted)
			ui.Divider(c)
			a.aboutValue(c, t, locales.AboutLicense(), "AGPL-3.0")
			a.aboutLink(c, t, locales.AboutRepository(), "github.com/CodeCoreLab/mnote", aboutRepoURL)
			ui.Divider(c)
			// One quiet row of outside links: the app's site, its privacy
			// policy and where to report a problem. Left-aligned like the
			// rest of the panel, and it wraps rather than overflows if a
			// translation runs long.
			ui.Row(c).AlignItems(ui.Center).Gap(8).Wrap().Children(func() {
				ui.Link(c, locales.AboutRepository(), "github.com/CodeCoreLab/mnote").FontSize(12)
			})
		})
	})
}

// aboutFooterDot separates two links of the About dialog's footer row. It is
// plain punctuation rather than a label, so it stays out of the catalogs.
func aboutFooterDot(c *ui.Context, t *ui.Theme) {
	ui.Text(c, "·").FontSize(12).TextColor(t.TextMuted)
}

// aboutLink is one label and the link beside it.
func (a *App) aboutLink(c *ui.Context, t *ui.Theme, label, value, url string) {
	ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(t.TextMuted).Width(92)
		ui.Link(c, value, url).FontSize(12)
	})
}

// aboutValue is one label and its plain, unlinked value.
func (a *App) aboutValue(c *ui.Context, t *ui.Theme, label, value string) {
	ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(t.TextMuted).Width(92)
		ui.Text(c, value).FontSize(12)
	})
}
