import "server-only";

import { serverEnv } from "@/lib/env";
import { hmacHex, signatureMessage, unixTimestamp } from "@/lib/hmac";
import {
  err,
  ok,
  type ErrorCode,
  type FieldError,
  type Result,
} from "@/types/result";

// Go を呼ぶ唯一の共通関数（設計/08 §4）。HMAC 署名・Authorization の付与・タイムアウト・Result 型への変換をここで行う。
// 秘密の値を使うので server-only（クライアントのコードから import したらビルドエラーになる）。

export type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  // ログイン中の管理者のセッショントークン。付けたときは必ずキャッシュしない
  sessionToken?: string;
  // 閲覧者・管理者の IP（ログイン試行の制限などに使う。署名の対象には含めない）
  clientIp?: string;
  // 公開系は "force-cache" + next.tags。管理系（sessionToken あり）は常に "no-store"
  cache?: RequestCache;
  next?: NextFetchRequestConfig;
  timeoutMs?: number;
};

const DEFAULT_TIMEOUT_MS = 10_000;

// 画面に出すメッセージ。Go のメッセージやスタックトレースはそのまま出さない（設計/08 §4）
const MESSAGES: Record<ErrorCode, string> = {
  VALIDATION_ERROR: "入力内容に誤りがあります",
  UNAUTHENTICATED: "ログインしてください",
  INVALID_CREDENTIALS: "ログインできませんでした。入力内容を確認してください",
  NOT_FOUND: "見つかりませんでした",
  CONFLICT: "ほかの画面で更新されたか、すでに使われています",
  PAYLOAD_TOO_LARGE: "送信する内容が大きすぎます",
  TOO_MANY_REQUESTS: "しばらく待ってから再度お試しください",
  INTERNAL_ERROR: "システムエラーが発生しました",
  NETWORK_ERROR: "サーバーに接続できませんでした",
};

// Go がそのまま返してよいコード。それ以外（INVALID_SIGNATURE など）は INTERNAL_ERROR として扱う
const PASS_THROUGH = new Set<string>([
  "VALIDATION_ERROR",
  "UNAUTHENTICATED",
  "INVALID_CREDENTIALS",
  "NOT_FOUND",
  "CONFLICT",
  "PAYLOAD_TOO_LARGE",
  "TOO_MANY_REQUESTS",
]);

type GoErrorBody = {
  error?: { code?: string; message?: string; details?: FieldError[] };
};

export type RequestConfig = {
  baseUrl: string;
  secret: string;
  fetch: typeof fetch;
  now: () => Date;
};

function defaultConfig(): RequestConfig {
  const env = serverEnv();
  return {
    baseUrl: env.API_BASE_URL,
    secret: env.API_HMAC_SECRET,
    fetch: (...args) => fetch(...args),
    now: () => new Date(),
  };
}

// request は Go の API を呼び、成功したらレスポンスの JSON（204 のときは undefined）を返す。
// path は "/api/v1/posts?page=1" のようにクエリ込みで渡す。署名にはこの文字列をそのまま使う。
export async function request<T>(
  path: string,
  options: RequestOptions = {},
  config: RequestConfig = defaultConfig(),
): Promise<Result<T>> {
  const method = options.method ?? "GET";
  const body = options.body === undefined ? "" : JSON.stringify(options.body);
  const ts = unixTimestamp(config.now());
  const signature = await hmacHex(
    config.secret,
    await signatureMessage(ts, method, path, body),
  );

  const headers: Record<string, string> = {
    Accept: "application/json",
    "X-Blog-Timestamp": ts,
    "X-Blog-Signature": signature,
  };
  if (body !== "") headers["Content-Type"] = "application/json";
  if (options.sessionToken)
    headers["Authorization"] = `Bearer ${options.sessionToken}`;
  if (options.clientIp) headers["X-Forwarded-Client-IP"] = options.clientIp;

  let res: Response;
  try {
    res = await config.fetch(config.baseUrl.replace(/\/$/, "") + path, {
      method,
      headers,
      body: body === "" ? undefined : body,
      // セッション付き（管理系）は必ずキャッシュしない（ほかの人に管理者のデータを返さないため）
      ...(options.sessionToken
        ? { cache: "no-store" as const }
        : { cache: options.cache, next: options.next }),
      signal: AbortSignal.timeout(options.timeoutMs ?? DEFAULT_TIMEOUT_MS),
    });
  } catch (e) {
    console.error("request: network error", { method, path, error: String(e) });
    return err("NETWORK_ERROR", MESSAGES.NETWORK_ERROR);
  }

  if (res.ok) {
    if (res.status === 204) return ok(undefined as T);
    try {
      return ok((await res.json()) as T);
    } catch {
      console.error("request: invalid JSON", {
        method,
        path,
        status: res.status,
      });
      return err("INTERNAL_ERROR", MESSAGES.INTERNAL_ERROR, {
        statusCode: res.status,
      });
    }
  }
  return toError(res, method, path);
}

async function toError(
  res: Response,
  method: string,
  path: string,
): Promise<Result<never>> {
  let goError: GoErrorBody["error"];
  try {
    goError = ((await res.json()) as GoErrorBody).error;
  } catch {
    goError = undefined;
  }
  const goCode = goError?.code ?? "";

  if (PASS_THROUGH.has(goCode)) {
    const code = goCode as ErrorCode;
    return err(code, MESSAGES[code], {
      statusCode: res.status,
      // 入力エラーと重複（409 のうちどの項目が重複したか）は項目を返す。画面で項目の下に出す
      details:
        code === "VALIDATION_ERROR" || code === "CONFLICT"
          ? goError?.details
          : undefined,
    });
  }
  // 署名の失敗（設定ミス）や 5xx は、画面には「システムエラー」とだけ出し、サーバーのログに残す
  console.error("request: API error", {
    method,
    path,
    status: res.status,
    code: goCode,
  });
  return err("INTERNAL_ERROR", MESSAGES.INTERNAL_ERROR, {
    statusCode: res.status,
  });
}
