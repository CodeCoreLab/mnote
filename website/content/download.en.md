---
title: "Download"
heading: "Download Mnote"
layout: download
lead: "Available for macOS, Windows and Linux. Pick the right package; install and update notes are below."
macos_title: "macOS 12 or later"
windows_title: "Windows 10 / 11 (64-bit)"
linux_title: "Linux"
notes_title: "Install notes"
notes:
  - text: "On macOS, Gatekeeper blocks the first launch: right-click the app and choose Open, or allow it under System Settings → Privacy & Security."
  - text: "If it still says the app is damaged or cannot be verified, the installer is not signed by Apple, so remove the quarantine flag by hand. Installing in /Applications usually needs sudo."
    code: "sudo xattr -dr com.apple.quarantine /Applications/Mnote.app"
  - text: "On Windows, SmartScreen warns about an unknown publisher: More info → Run anyway."
  - text: "On Linux the deb and rpm install into /opt and update through the package manager, not the app itself; other distributions can use the tar.gz from the release."
  - text: "The app does not check for updates. To move to a new version, download the current installer and install over it; settings and drafts are kept."
license_note: "Mnote is open source under the MIT license; the source and every release live on GitHub."
---
