import "server-only";

import { headers } from "next/headers";

// 閲覧者・管理者の IP（Go のログイン試行の制限などに使う）。
// Cloudflare が付ける CF-Connecting-IP だけを信じる（X-Forwarded-For は利用者が自由に書けるため使わない）。
// ローカル（Cloudflare を通らない）では付かないので undefined になる。
export async function getClientIp(): Promise<string | undefined> {
  const ip = (await headers()).get("cf-connecting-ip")?.trim();
  return ip || undefined;
}
