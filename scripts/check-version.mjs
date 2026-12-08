// 版本号只维护在 package.json；src-mygo/mygo.json 的 version 是 MyGo 打包与
// Desktop.AppVersion() 读取的唯一来源，目前无法自动继承，必须与 package.json 一致。
// 这个脚本让不一致在 check:static / test:regression / build 时直接失败，
// 并在报错里给出修复命令。
import { readFileSync } from "node:fs";

const pkg = JSON.parse(readFileSync(new URL("../package.json", import.meta.url), "utf8"));
const app = JSON.parse(readFileSync(new URL("../src-mygo/mygo.json", import.meta.url), "utf8"));

const semver = /^\d+\.\d+\.\d+$/;
for (const [file, version] of [
  ["package.json", pkg.version],
  ["src-mygo/mygo.json", app.version],
]) {
  if (typeof version !== "string" || !semver.test(version)) {
    fail(`${file} 的 version 必须是 X.Y.Z 格式，当前为 ${JSON.stringify(version)}`);
  }
}

if (pkg.version !== app.version) {
  fail(
    `版本号不一致：package.json=${pkg.version}，src-mygo/mygo.json=${app.version}。\n` +
      `修复：把两处改成同一个版本。改了代码就要升版本，例如\n` +
      `  bun run version:bump patch`,
  );
}

console.log(`version ok: ${pkg.version}`);

function fail(message) {
  console.error(`[check-version] ${message}`);
  process.exit(1);
}
