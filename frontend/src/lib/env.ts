import "server-only";
import { z } from "zod";

// サーバー側だけで使う環境変数（設計/07 §4）。秘密の値を含むので、クライアントのコードから読み込まない（server-only）。
// 値が足りない・形式が違うときは、最初に使った時点でエラーにする（ビルド時に秘密の値がなくても build できるように、読み込み時には検証しない）。
const hex64 = z
  .string()
  .regex(
    /^[0-9a-f]{64}$/,
    "64 桁の 16 進数（openssl rand -hex 32）で指定してください",
  );

const serverEnvSchema = z.object({
  API_BASE_URL: z.url(),
  API_HMAC_SECRET: hex64,
  CRON_SECRET: hex64,
});

// ブラウザにも埋め込まれる値（NEXT_PUBLIC_）。ビルド時に値が決まる
const publicEnvSchema = z.object({
  NEXT_PUBLIC_SITE_URL: z.url(),
  NEXT_PUBLIC_SCHEDULED_PUBLISH_TIME: z
    .string()
    .regex(/^([01]\d|2[0-3]):[0-5]\d$/)
    .default("07:00"),
  NEXT_PUBLIC_TURNSTILE_SITE_KEY: z.string().min(1),
  NEXT_PUBLIC_MEDIA_BASE_URL: z.url(),
});

export type ServerEnv = z.infer<typeof serverEnvSchema>;
export type PublicEnv = z.infer<typeof publicEnvSchema>;

type Source = Record<string, string | undefined>;

function parse<T>(schema: z.ZodType<T>, source: Source, label: string): T {
  const result = schema.safeParse(source);
  if (!result.success) {
    // 値そのものは出さない（秘密の値を含むため）。どの変数が足りないかだけを出す
    const names = result.error.issues.map((i) => i.path.join(".")).join(", ");
    throw new Error(
      `${label} の環境変数が足りないか、形式が違います: ${names}`,
    );
  }
  return result.data;
}

export function parseServerEnv(source: Source): ServerEnv {
  return parse(serverEnvSchema, source, "サーバー");
}

export function parsePublicEnv(source: Source): PublicEnv {
  return parse(publicEnvSchema, source, "公開");
}

let cachedServerEnv: ServerEnv | undefined;

// serverEnv はサーバーの環境変数を検証して返す（1 回だけ検証する）。
export function serverEnv(): ServerEnv {
  cachedServerEnv ??= parseServerEnv(process.env);
  return cachedServerEnv;
}

// publicEnv は NEXT_PUBLIC_ の値を返す。Next.js はビルド時に process.env.NEXT_PUBLIC_xxx を値に置き換えるので、1 つずつ書く
export function publicEnv(): PublicEnv {
  return parsePublicEnv({
    NEXT_PUBLIC_SITE_URL: process.env.NEXT_PUBLIC_SITE_URL,
    NEXT_PUBLIC_SCHEDULED_PUBLISH_TIME:
      process.env.NEXT_PUBLIC_SCHEDULED_PUBLISH_TIME,
    NEXT_PUBLIC_TURNSTILE_SITE_KEY: process.env.NEXT_PUBLIC_TURNSTILE_SITE_KEY,
    NEXT_PUBLIC_MEDIA_BASE_URL: process.env.NEXT_PUBLIC_MEDIA_BASE_URL,
  });
}
