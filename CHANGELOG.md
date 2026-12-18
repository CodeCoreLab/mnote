# Changelog

## 0.2.0

同步上游 ZPad 0.7.1 → 0.9.1（44 commits，106 文件 +16,536 行），本机基于
zpad 0.9.1 重放 Mnote 全部自有改动（品牌、托盘、启动项、About 收敛、移除
检查更新）。

### 新增（上游同步）

- 支持固定标签（pin），固定后移至左侧固定区并防止误关闭
- 支持打开最近工作区 / 最近文件
- Markdown 预览改为左右分栏预览，预览支持文档大纲（TOC）
- Markdown 编辑时回车自动续写列表；编辑器设置「缩进跟随文件」
- 图片粘贴上传 ImgURL 图床；设置窗口支持打开配置目录
- 侧栏「目录」可浏览主目录并打开文件；双击标签栏空白处新建文件
- 编辑器字号 `⌘/Ctrl+=`、`⌘/Ctrl+-`、滚轮缩放；部分功能支持自定义快捷键
- 状态栏自动换行开关（`Alt+Z`）
- 大文件只读行数上限 50 万 → 100 万行，只读提示展示具体原因
- 工作区支持文件变化监听
- 升级：MyGo 框架 v0.10.0 → v0.11.1；Go 依赖 go.sum 同步
- Linux：与 Windows 一致的自绘标题栏；图标过小修复
- 修复：Markdown 预览 TOC 被重置

### 保留（Mnote 自有）

- 品牌全量 Mnote（`com.codecorelab.mnote`）；窗口标题 / About / 日志名
  `mnote.log` / 环境变量 `MNOTE_LOG` / `MNOTE_DATA_DIR` / `MNOTE_STATS`
- 托盘：最小化到托盘、启动时隐藏、暂停/恢复后台、关窗不退出（`closeToTray`）
- 移除检查更新（上游 `updates` 块、签名密钥注入、update 清单产出全部不保留，
  断言测试同步）
- About 收敛：仅项目仓库链接，无作者页/博客/产品页；AGPL-3.0 全量传染声明
  （NOTICE）

### 验证

- 模块路径全量 `github.com/CodeCoreLab/mnote`；`helloxz/zpad` 0 命中
- 构建与测试走 GitHub Actions（release.yml 新增 Windows 编译冒烟步）

## 0.1.2

许可证回正与署名补齐。

- 变更：许可证 **MIT → AGPL-3.0**。本仓库为上游 [ZPad](https://github.com/helloxz/zpad)
  （AGPL-3.0）的二次开发版本，`internal/vim/`、`internal/texttools/`、`internal/caseconv/`、
  `internal/files/`、`internal/atomicfile/` 等目录下多个源文件与上游逐字节相同，
  属派生作品。AGPL-3.0 要求派生作品整体以同许可分发。
- 新增：根目录 `NOTICE`，载明上游项目、许可、版权归属与派生范围清单
- 新增：应用内关于对话框显示 `AGPL-3.0`
- 变更：Root README 许可段改为 AGPL-3.0，并订正「重写与新增的代码以 MIT 发布」的表述

0.1.1 的许可变更已撤回：仅备注「上游部分仍受 AGPL-3.0 约束」不满足整体传染要求。

## 0.1.1

许可证变更与功能收敛。

- 变更：许可证 AGPL-3.0 → **MIT**（上游 ZPad 部分仍受其 AGPL-3.0 条款约束）
- 移除：应用内「检查更新」——菜单项、工具栏按钮、`updater` 插件注册、
  `mygo.json` 的 `updates` 配置与发布流水线的签名私钥注入
- 移除：关于对话框的「联系作者」区段（博客 / X / 更多产品）
- 变更：关于对话框仅保留版本、许可证与项目仓库

安装包因此变小：主程序 22 MB → 17.7 MB，Windows 安装包 6.7 MB → 5.7 MB。

## 0.1.0

Mnote 首个版本，基于 ZPad 0.7.1 二次开发。

- 新增：系统托盘图标，双态（正常 / 异常）
- 新增：托盘菜单，含显示主窗口、暂停监控、开机自启、查看日志、退出
- 新增：开机自启，托盘勾选与设置项双向同步，写入后回读校验
- 新增：关闭窗口收进托盘继续运行，可在设置关闭（`closeToTray`，默认开）
- 新增：开机自启启动时不显示主窗口，仅驻留托盘
- 新增：退出被取消时清除退出标记，避免下次关窗直接退出
- 变更：应用名 ZPad → Mnote，标识 `com.xiaoz.zpad` → `com.codecorelab.mnote`
- 变更：日志名 `zpad.log` → `mnote.log`，环境变量 `ZPAD_LOG` → `MNOTE_LOG`
- 沿用：分栏、标签、Markdown 预览、跨文件搜索、Vim 模式、代码片段、文本对比、20 套主题、中英双语

## 上游历史

以下为 ZPad（github.com/helloxz/zpad）的变更记录，功能均已继承。

### 0.7.1

- 优化：内存占用
- 优化：大文件加载

### 0.7.0

- 新增：代码片段
- 新增：选中文本可自动加行号
- 新增：文本对比
- 优化：Windows 便携版打包移除外层目录
- 优化：支持关闭工作区
