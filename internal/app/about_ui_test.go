package app

import (
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/CodeCoreLab/mnote/internal/settings"
	"github.com/CodeCoreLab/mnote/locales"
)

func TestAboutDialogShowsLicenseAndRepository(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.aboutOpen = true
	tt := ui.NewTester(a.View, 900, 700)
	for _, want := range []string{
		"Mnote",
		locales.AboutTagline(),
		locales.AboutVersion(Version),
		locales.AboutLicense(),
		"AGPL-3.0",
		"github.com/CodeCoreLab/mnote",
	} {
		if !tt.HasText(want) {
			t.Errorf("about dialog does not show %q; texts %q", want, tt.Texts())
		}
	}
}

// The author section is gone: none of its links is drawn, in either language.
// This is the assertion that the removal stays removed — deleting the code
// alone would leave a future edit free to bring it back unnoticed.
func TestAboutDialogHasNoAuthorSection(t *testing.T) {
	gone := []string{
		"联系作者", "Contact the Author",
		"博客", "Blog",
		"@xiaozblog",
		"xphub.dev", "更多产品", "More Products",
	}
	for _, locale := range []string{"zh-Hans", "en"} {
		loc := locale
		i18n.SetLocaleFunc(func() string { return loc })
		a := New(settings.Default(), t.TempDir())
		a.aboutOpen = true
		tt := ui.NewTester(a.View, 900, 700)
		texts := strings.Join(tt.Texts(), "\n")
		for _, bad := range gone {
			if strings.Contains(texts, bad) {
				t.Errorf("about dialog in %s still shows %q; texts %q", loc, bad, tt.Texts())
			}
		}
	}
	i18n.SetLocaleFunc(func() string { return "en" })
}

// The toolbar's info button is the second way into the About dialog.
func TestToolbarAboutButtonOpensDialog(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	tt := ui.NewTester(a.View, 1200, 800)
	if err := tt.Click(locales.AboutApp()); err != nil {
		t.Fatal(err)
	}
	if !a.aboutOpen {
		t.Fatal("the toolbar's About button did not open the dialog")
	}
	tt.Frame()
	if !tt.HasText(locales.AboutTagline()) {
		t.Fatalf("the About dialog did not show; texts %q", tt.Texts())
	}
}

// The license states the terms, so it is plain text: only the project is a
// link now that the author's pages are gone.
func TestAboutLinksOpenInBrowser(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.aboutOpen = true
	tt := ui.NewTester(a.View, 900, 700)
	if err := tt.Click("AGPL-3.0"); err != nil {
		t.Fatal(err)
	}
	if got := tt.OpenedURLs(); len(got) != 0 {
		t.Fatalf("the license opened %q, want no link", got)
	}

	if err := tt.Click("github.com/CodeCoreLab/mnote"); err != nil {
		t.Fatalf("click the repository link: %v", err)
	}
	got := tt.OpenedURLs()
	if len(got) != 1 || got[0] != aboutRepoURL {
		t.Fatalf("the repository link opened %q, want %q", got, aboutRepoURL)
	}
}

// The toolbar has no update button: this app does not check for updates.
func TestToolbarHasNoUpdateButton(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	tt := ui.NewTester(a.View, 1200, 800)
	frame := strings.Join(tt.Texts(), "\n")
	for _, bad := range updateLabels {
		if strings.Contains(frame, bad) {
			t.Fatalf("the toolbar still shows %q", bad)
		}
	}
}

func TestAboutDialogCloses(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.aboutOpen = true
	tt := ui.NewTester(a.View, 900, 700)
	if tt.HasText(locales.Close()) {
		t.Fatalf("the about dialog still shows a close button; texts %q", tt.Texts())
	}

	// A corner of the window is the backdrop, outside the centered panel.
	tt.ClickAt(10, 10)
	tt.Frame()
	if a.aboutOpen {
		t.Fatal("clicking the backdrop did not close the about dialog")
	}

	a.aboutOpen = true
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.aboutOpen {
		t.Fatal("Escape did not close the about dialog")
	}
}

// The About dialog shows the icon the app embeds, and keeps the letter
// mark when the binary carries none, as in these tests.
func TestAboutIconLoads(t *testing.T) {
	a := New(settings.Default(), t.TempDir())
	a.readAboutIcon("../../resources/icon.png")
	if a.aboutIcon == nil {
		t.Fatal("resources/icon.png did not decode")
	}
	if w, h := ui.ImageSize(a.aboutIcon); w != aboutIconMaxSide || h != aboutIconMaxSide {
		t.Fatalf("the app icon is %vx%v, want %dx%d", w, h, aboutIconMaxSide, aboutIconMaxSide)
	}

	a.aboutOpen = true
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	if !tt.HasText(locales.AboutVersion(Version)) {
		t.Fatalf("the dialog with an icon does not show the version; texts %q", tt.Texts())
	}

	// A missing file leaves the fallback in place rather than failing.
	missing := New(settings.Default(), t.TempDir())
	missing.readAboutIcon("../../resources/missing.png")
	if missing.aboutIcon != nil {
		t.Fatal("a missing icon was reported as loaded")
	}
}

// main embeds resources/icon.png: the dialog decodes it through SetAppIcon.
func TestAboutIconFromTheApp(t *testing.T) {
	data, err := os.ReadFile("../../resources/icon.png")
	if err != nil {
		t.Fatal(err)
	}
	a := New(settings.Default(), t.TempDir())
	a.SetAppIcon(data)
	a.loadAboutIcon()
	if a.aboutIcon == nil {
		t.Fatal("the embedded icon did not decode")
	}
	if w, h := ui.ImageSize(a.aboutIcon); w != aboutIconMaxSide || h != aboutIconMaxSide {
		t.Fatalf("the embedded icon is %vx%v, want %dx%d", w, h, aboutIconMaxSide, aboutIconMaxSide)
	}

	// Without one, the letter mark stays.
	bare := New(settings.Default(), t.TempDir())
	bare.loadAboutIcon()
	if bare.aboutIcon != nil {
		t.Fatal("an app without an icon reported one")
	}
}
