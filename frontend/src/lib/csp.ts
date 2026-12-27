// Content-Security-Policy を組み立てる（非公開「セキュリティ設計」§8）。
// - 公開画面: 静的に配信するので nonce を使わない（next.config.ts の headers() で付ける）
// - ログイン画面: 静的な画面なので nonce を使わない。Turnstile を読み込めるようにする
// - 管理画面（ログイン後。もともと動的）: proxy.ts で毎回 nonce を作り、厳しい CSP にする

const TURNSTILE_ORIGIN = "https://challenges.cloudflare.com";

type Options = {
  // 画像の配信元（R2 の独自ドメイン）
  mediaOrigin?: string;
  // 開発サーバー（React の開発用の機能が eval を使う）
  isDev: boolean;
};

function join(directives: Record<string, string[]>): string {
  return Object.entries(directives)
    .map(([k, v]) => (v.length > 0 ? `${k} ${v.join(" ")}` : k))
    .join("; ");
}

function origins(o: Options): string[] {
  return o.mediaOrigin ? [o.mediaOrigin] : [];
}

const common = {
  "object-src": ["'none'"],
  "base-uri": ["'self'"],
  "frame-ancestors": ["'none'"],
  "form-action": ["'self'"],
};

export function publicCsp(o: Options): string {
  return join({
    "default-src": ["'self'"],
    "img-src": ["'self'", ...origins(o), "data:"],
    "script-src": [
      "'self'",
      "'unsafe-inline'",
      ...(o.isDev ? ["'unsafe-eval'"] : []),
    ],
    "style-src": ["'self'", "'unsafe-inline'"],
    ...common,
  });
}

export function loginCsp(o: Options): string {
  return join({
    "default-src": ["'self'"],
    "img-src": ["'self'", "data:"],
    "script-src": [
      "'self'",
      "'unsafe-inline'",
      TURNSTILE_ORIGIN,
      ...(o.isDev ? ["'unsafe-eval'"] : []),
    ],
    "style-src": ["'self'", "'unsafe-inline'"],
    "frame-src": [TURNSTILE_ORIGIN],
    ...common,
  });
}

export function adminCsp(
  nonce: string,
  o: Options & { r2Origin?: string },
): string {
  return join({
    "default-src": ["'self'"],
    "script-src": [
      "'self'",
      `'nonce-${nonce}'`,
      "'strict-dynamic'",
      TURNSTILE_ORIGIN,
      ...(o.isDev ? ["'unsafe-eval'"] : []),
    ],
    // style 属性（UI 部品が使う）は nonce では許可できないので 'unsafe-inline' にする
    "style-src": ["'self'", "'unsafe-inline'"],
    "img-src": ["'self'", ...origins(o), "blob:", "data:"],
    "connect-src": ["'self'", ...(o.r2Origin ? [o.r2Origin] : [])],
    "frame-src": [TURNSTILE_ORIGIN],
    ...common,
  });
}

// newNonce は 16 バイトの乱数を base64 にする（Web Crypto API なので Workers でも動く）
export function newNonce(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  return btoa(String.fromCharCode(...bytes));
}

export function originOf(url: string | undefined): string | undefined {
  if (!url) return undefined;
  try {
    return new URL(url).origin;
  } catch {
    return undefined;
  }
}
