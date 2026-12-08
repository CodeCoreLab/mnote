# Mnote

轻量、原生、纯粹的文本编辑器。基于 [MyGo](https://mygo.run/) 框架开发，没有插件、没有云同步、没有 Git、没有 AI、没有 WebView。

在 [ZPad](https://github.com/helloxz/zpad) 基础上二次开发，补齐系统托盘驻留、托盘菜单、开机自启与后台运行，面向常驻桌面的使用方式。

## 与上游的差异

| 能力 | 上游 ZPad | Mnote |
|---|---|---|
| 系统托盘图标 | 无 | 有，双态（正常 / 异常） |
| 托盘菜单 | 无 | 五项：显示窗口、暂停监控、开机自启、查看日志、退出 |
| 开机自启 | 无 | 有，设置项与托盘双向同步 |
| 关闭窗口 | 退出应用 | 收进托盘继续运行（可在设置关闭） |
| 单实例 | 有 | 有（沿用上游） |

其余编辑器能力与上游一致：分栏、标签、Markdown 预览、搜索、Vim 模式、代码片段、文本对比、主题、中英双语。

## 功能特点

- 支持打开整个项目，文件树随点随开
- 支持常见文本格式：txt、md、css、js、json、yaml、yml、html、conf、toml、go、py、php 等
- 原生渲染，不使用 WebView，启动快、内存占用更低
- 跨平台：Windows、macOS、Linux
- 支持左右、上下分屏查看与编辑
- 系统托盘常驻，窗口可收进托盘
- 支持 Markdown 原生预览
- 内置 20 套主题，可跟随系统
- 支持中文、英文双语切换
- 内置基础文本工具：查找、替换、大小写转换等

## 快捷键

macOS 使用 `⌘`（Command），Windows / Linux 使用 `Ctrl`；`⌃` 表示 macOS 的 Control 键。

### 文件

| 动作 | macOS | Windows / Linux |
| --- | --- | --- |
| 新建文件 | `⌘N` | `Ctrl+N` |
| 打开文件 | `⌘O` | `Ctrl+O` |
| 打开文件夹 | `⌘⇧O` | `Ctrl+Shift+O` |
| 保存 | `⌘S` | `Ctrl+S` |
| 另存为 | `⌘⇧S` | `Ctrl+Shift+S` |
| 关闭当前标签 | `⌘W` | `Ctrl+W` |

### 编辑

| 动作 | macOS | Windows / Linux |
| --- | --- | --- |
| 撤销 / 重做 | `⌘Z` / `⌘⇧Z` | `Ctrl+Z` / `Ctrl+Shift+Z` |
| 查找 | `⌘F` | `Ctrl+F` |
| 替换 | `⌘⌥F` | `Ctrl+H` |
| 下一个 / 上一个匹配 | `⌘G` / `⌘⇧G` | `F3` / `Shift+F3` |
| 跳转到行 | `⌃G` | `Ctrl+G` |
| 切换注释 | `⌘/` | `Ctrl+/` |
| 选择下一个相同文本 | `⌘D` | `Ctrl+D` |
| 选择所有相同文本 | `⌘⇧L` | `Ctrl+Shift+L` |
| 删除当前行 | `⌘⇧K` | `Ctrl+Shift+K` |

### 视图

| 动作 | macOS | Windows / Linux |
| --- | --- | --- |
| 切换侧栏 | `⌘B` | `Ctrl+B` |
| 切换分屏 | `⌘\` | `Ctrl+\` |
| 在所有已打开文件中搜索 | `⌘⇧F` | `Ctrl+Shift+F` |
| 切换 Markdown 预览 | `⌘⇧V` | `Ctrl+Shift+V` |
| 在浏览器中打开 HTML | `⌘⇧B` | `Ctrl+Shift+B` |
| 打开设置 | `⌘,` | `Ctrl+,` |

## 构建

需要 Go 1.27.4 或更新版本。

```bash
go tool mygo dev          # 开发版，改 .go 自动重启
go test ./... && go vet ./...
go tool mygo build        # 打包
```

推送 tag 触发发布打包。日常改动由 `.github/workflows/build.yml` 做 vet、test 与三平台编译校验。

## 许可证

**AGPL-3.0**。完整条文见 [`LICENSE`](LICENSE)，上游版权与派生范围见 [`NOTICE`](NOTICE)。

Mnote 是 [ZPad](https://github.com/helloxz/zpad)（AGPL-3.0）的**二次开发版本**。
`internal/vim/`、`internal/texttools/`、`internal/caseconv/`、`internal/files/`、
`internal/atomicfile/` 等目录下的多个源文件与上游逐字节相同，属派生作品而非独立重写。
依 AGPL-3.0 条款，本作品整体以同许可分发，不得降级为 MIT。

0.1.1 曾将整体许可标注为 MIT 并备注「上游部分仍受 AGPL-3.0 约束」——该处理不满足
AGPL-3.0 的整体传染要求，已于 0.1.2 撤回。
