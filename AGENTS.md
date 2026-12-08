# AGENTS.md

本文件给在此仓库工作的 AI agent / 协作者提供约定。

## 版本约定（必须遵守）

**任何代码修改都必须升版本，打包前必须升版本。** 没有例外，修复、重构、
文案改动、依赖升级都算。版本号在 `package.json` 和 `src-mygo/mygo.json` 两处，
只能通过下面的命令改：

```bash
bun run version:bump patch   # 或 minor / major
```

| 规则 | 怎么强制 |
|---|---|
| 改了代码就升版本 | 人工审查；提交信息与 zip 文件名里的版本对不上就打回 |
| 两处版本一致 | `bun run check:version`，已接入 `check:static`、`test:regression`、`build`；`mygo build` 走 `buildCommand` 也会被拦下 |
| 前端/测试不硬编码版本号 | 浏览器回退与测试从 `package.json` 导入 `APP_VERSION`，`rg '0\.3\.' src` 应只命中 `package.json` 与 `mygo.json` |

## 打包约定（StructSheet）

打包时**只**产出 **Windows x64 免安装（portable）包**，并用 zip 交付，其它产物一律不打：

1. 构建（免安装，跳过 NSIS 安装包）：
   ```bash
   cd src-mygo && go tool mygo build -platform windows/amd64 -skip-installer
   ```
2. 压缩 `src-mygo/dist/windows-amd64/` 目录内容（`StructSheet.exe` + 图标 + `.mygo-files`）为：
   ```
   C:\Users\zhu\Downloads\structsheet-<version>-windows-amd64-portable.zip
   ```
3. **不要**生成：arm64 产物、NSIS 安装包（`*-setup-*.exe`）、macOS/Linux 或其它平台包。

版本号取自仓库根 `package.json` 的 `version`。打包前先确认 `bun run check:version`
通过，且版本比上一个交付包高。

## 构建 / 测试

```bash
bun install --frozen-lockfile
bun run test:regression        # tsc + go vet + go test ./... + vitest
bun run build                  # 前端 tsc + vite build
```

技术栈：MyGo（Go + WebView2）桌面壳 + `src-mygo/` 后端；React 19 + Vite 8 + TypeScript 7 前端。
