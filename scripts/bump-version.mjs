// 升版本：只改 package.json，然后同步到 src-mygo/mygo.json。
// 用法：bun run version:bump [patch|minor|major]
// 任何代码修改都必须升版本；每次打包前先跑这个。
import { readFileSync, writeFileSync } from "node:fs";

const pkgPath = new URL("../package.json", import.meta.url);
const appPath = new URL("../src-mygo/mygo.json", import.meta.url);
const lockPath = new URL("../bun.lock", import.meta.url);

const bump = (process.argv[2] ?? "patch").toLowerCase();
if (!["patch", "minor", "major"].includes(bump)) {
  console.error(`用法：bun run version:bump [patch|minor|major]，收到 ${bump}`);
  process.exit(1);
}

const pkg = JSON.parse(readFileSync(pkgPath, "utf8"));
const app = JSON.parse(readFileSync(appPath, "utf8"));
const current = pkg.version;
if (app.version !== current) {
  console.error(
    `先解决不一致：package.json=${current}，src-mygo/mygo.json=${app.version}`,
  );
  process.exit(1);
}

const [major, minor, patch] = current.split(".").map(Number);
const next = (
  bump === "major" ? [major + 1, 0, 0]
  : bump === "minor" ? [major, minor + 1, 0]
  : [major, minor, patch + 1]
).join(".");

pkg.version = next;
app.version = next;
writeFileSync(pkgPath, JSON.stringify(pkg, null, 2) + "\n");
writeFileSync(appPath, JSON.stringify(app, null, 2) + "\n");

// bun.lock 的 workspaces[""] 不记录版本，无需改动；确认一下。
const lock = readFileSync(lockPath, "utf8");
if (lock.includes(`"version": "${current}"`)) {
  console.error(`bun.lock 里出现旧版本 ${current}，请手动检查`);
  process.exit(1);
}

console.log(`version: ${current} -> ${next}`);
