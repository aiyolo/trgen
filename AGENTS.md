# AGENTS.md

本文件给在此仓库工作的 AI agent / 协作者提供约定。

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

版本号取自仓库根 `package.json` 的 `version`。

## 构建 / 测试

```bash
bun install --frozen-lockfile
bun run test:regression        # tsc + go vet + go test ./... + vitest
bun run build                  # 前端 tsc + vite build
```

技术栈：MyGo（Go + WebView2）桌面壳 + `src-mygo/` 后端；React 19 + Vite 8 + TypeScript 7 前端。
