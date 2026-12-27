// Go と共通の HMAC 署名（backend/internal/hmacsig と同じ計算）。
// Web Crypto API だけを使うので、Node.js でも Cloudflare Workers でも同じコードで動く。
//
// 署名の対象: `タイムスタンプ\nメソッド\nパス（クエリ込み）\nsha256(本文) の 16 進数`
// 鍵は 16 進数の文字列をデコードせず、その文字列のバイト列をそのまま使う（Go 側と合わせている）。

const encoder = new TextEncoder();

function toHex(buf: ArrayBuffer): string {
  return Array.from(new Uint8Array(buf), (b) =>
    b.toString(16).padStart(2, "0"),
  ).join("");
}

export async function sha256Hex(data: string): Promise<string> {
  return toHex(await crypto.subtle.digest("SHA-256", encoder.encode(data)));
}

export async function signatureMessage(
  timestamp: string,
  method: string,
  path: string,
  body: string,
): Promise<string> {
  return [timestamp, method.toUpperCase(), path, await sha256Hex(body)].join(
    "\n",
  );
}

export async function hmacHex(
  secret: string,
  message: string,
): Promise<string> {
  const key = await crypto.subtle.importKey(
    "raw",
    encoder.encode(secret),
    { name: "HMAC", hash: "SHA-256" },
    false,
    ["sign"],
  );
  return toHex(await crypto.subtle.sign("HMAC", key, encoder.encode(message)));
}

// unixTimestamp は署名に使う現在時刻（秒）。
export function unixTimestamp(now: Date = new Date()): string {
  return Math.floor(now.getTime() / 1000).toString();
}
