# 06 · 版本与发布（不再提供应用内更新检查）

> 2026-11-26 起，Mnote **不提供检查更新**：没有菜单项、没有工具栏按钮，
> 也不注册 MyGo 的 updater 插件。用户更新版本的方式是重新下载安装包。

## 1. 为什么去掉

托盘驻留版的定位是「装好就不动」的本地编辑器。应用内更新需要：

- 一套 Ed25519 私钥长期保管在发布流水线里（泄露即可伪造更新包）
- 每个平台一份签名清单与增量包
- 更新窗口、失败回退、版本漂移提示等一整套状态机

这些成本换来的收益，对一个内部分发的编辑器不成立。需要新版本时重装即可，
安装包本身 6.7 MB。

## 2. 现状：发布产出什么

`.github/workflows/release.yml` 在推送 `v*` tag 时构建三平台产物并上传到
GitHub Releases 草稿：

| 平台 | 产物 |
|---|---|
| Windows | `mnote-setup-<v>-amd64.exe`（NSIS 安装包）、`mnote-<v>-windows-amd64-portable.zip`（绿色版） |
| macOS | `mnote-<v>-arm64.dmg`、`mnote-<v>-amd64.dmg` |
| Linux | `mnote_<v>_amd64.deb`、`mnote-<v>-1.x86_64.rpm`、`mnote-<v>-linux-amd64.tar.gz` |

外加 `install.sh` / `install.ps1` / `SHA256SUMS`。

**不再产出**：`update-<target>.json` 签名清单、`*.delta` 增量包。

tag 必须与 `mygo.json` 的 `version` 一致，`release.yml` 开头有断言：

```bash
want="v$(jq -r .version mygo.json)"
[ "$GITHUB_REF_NAME" = "$want" ] || { echo "::error::tag $GITHUB_REF_NAME does not match $want"; exit 1; }
```

## 3. 已移除的东西（勿重新引入）

| 位置 | 移除内容 |
|---|---|
| `main.go` | `mygo.Use(native.New(updater.Options{...}))` 与两个 updater 插件导入 |
| `internal/app/app.go` | `checkUpdates func()` 字段与其初始化 |
| `internal/app/menu.go` | 应用菜单与帮助菜单里的「检查更新…」两项 |
| `internal/app/view.go` | 右侧工具栏的检查更新按钮 |
| `internal/app/icons.go` | `iconUpdate` 图标 |
| `locales/*.json` | `checkForUpdates` 键（两语言） |
| `mygo.json` | `updates` 整块（含 `publicKey`、`github`） |
| `.github/workflows/release.yml` | `MYGO_UPDATER_PRIVATE_KEY` 注入三处 |

`mygo.json` 没有 `updates` 时 `go tool mygo build` 不生成清单、不签名，
`-upload` 只上传二进制与安装包。

## 4. 回归保护

`release_test.go` 的 `TestUpdatesAreNotConfigured` 断言 `updates` 块不存在；
`internal/app/menu_test.go` 的 `TestNoCheckForUpdatesMenuEntry` 与
`TestNoToolbarCheckForUpdatesButton` 按文案断言菜单和工具栏里没有该入口；
`internal/app/about_ui_test.go` 的 `TestToolbarHasNoUpdateButton` 覆盖工具栏。

删代码只是一次动作，断言才让它保持删除。要重新加回应用内更新，
先删掉这四条断言，并同步恢复本节表格里的所有位置。

## 5. Linux 包管理更新仍可用

`.deb` / `.rpm` 由系统包管理器升级（`apt upgrade` / `dnf upgrade`），
这条路径与应用内更新无关，没有被动过。
