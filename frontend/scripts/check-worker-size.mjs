// Workers 向けビルド（.open-next）の圧縮後のサイズを測る（設計/02 §3.1・設計/07 §5）。
// 無料プランの上限は圧縮後 3MiB。2.5MiB を超えたら警告、3MiB を超えたら失敗にする。
// wrangler の dry-run でまとめた結果を gzip して測る（Cloudflare には送らない）。
import { execFileSync } from "node:child_process";
import {
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  statSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { gzipSync } from "node:zlib";

const WARN = 2.5 * 1024 * 1024;
const LIMIT = 3 * 1024 * 1024;

const outdir = mkdtempSync(join(tmpdir(), "worker-size-"));
try {
  execFileSync("npx", ["wrangler", "deploy", "--dry-run", "--outdir", outdir], {
    stdio: ["ignore", "ignore", "inherit"],
  });
  let raw = 0;
  let gzip = 0;
  const walk = (dir) => {
    for (const name of readdirSync(dir)) {
      const path = join(dir, name);
      if (statSync(path).isDirectory()) walk(path);
      else if (!name.endsWith(".map") && name !== "README.md") {
        const buf = readFileSync(path);
        raw += buf.length;
        gzip += gzipSync(buf, { level: 9 }).length;
      }
    }
  };
  walk(outdir);
  const mib = (n) => (n / 1024 / 1024).toFixed(2);
  console.log(
    `Worker のサイズ: ${mib(raw)} MiB（圧縮後 ${mib(gzip)} MiB / 上限 3 MiB）`,
  );
  if (gzip > LIMIT) {
    console.error(
      "圧縮後のサイズが 3MiB を超えています（無料プランではデプロイできません）",
    );
    process.exit(1);
  }
  if (gzip > WARN) {
    console.warn("警告: 圧縮後のサイズが 2.5MiB を超えています");
  }
} finally {
  rmSync(outdir, { recursive: true, force: true });
}
