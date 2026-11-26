---
title: "下载"
heading: "下载 Mnote"
layout: download
lead: "macOS、Windows 与 Linux 都能用。选对包，安装和更新方式见下方说明。"
macos_title: "macOS 12 及以上"
windows_title: "Windows 10 / 11（64 位）"
linux_title: "Linux"
notes_title: "安装说明"
notes:
  - text: "macOS 首次打开会被 Gatekeeper 拦下：右键应用 → 打开，或到「系统设置 → 隐私与安全性」里选「仍要打开」。"
  - text: "仍提示「已损坏」或「无法验证开发者」：安装包没有 Apple 开发者签名，需要手动去掉隔离属性。装在 /Applications 时一般要加 sudo。"
    code: "sudo xattr -dr com.apple.quarantine /Applications/Mnote.app"
  - text: "Windows 会提示「未知发布者」：点「更多信息」→「仍要运行」。"
  - text: "Linux 的 deb / rpm 装到 /opt，由包管理器更新，不参与应用内自更新；其他发行版可以用 Releases 里的 tar.gz 压缩包。"
  - text: "应用不检查更新。换新版本时，下载本期安装包覆盖安装即可，设置与草稿不受影响。"
license_note: "Mnote 以 MIT 许可开源，源码和每个版本都在 GitHub 上。"
---
