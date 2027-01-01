"use client";

import Link from "next/link";
import { useSyncExternalStore } from "react";
import { ADMIN_HINT_COOKIE, ADMIN_HINT_VALUE } from "@/constants/adminHint";

// Cookie の変更の通知は受け取らない（ログイン・ログアウトは別の画面で行い、戻ると読み直される）
const subscribe = () => () => {};

const hasAdminHint = () =>
  document.cookie
    .split("; ")
    .includes(`${ADMIN_HINT_COOKIE}=${ADMIN_HINT_VALUE}`);

// ログイン中の管理者にだけ出す、管理画面へのリンク。
// 公開画面の HTML は全員で共通（静的に配信）なので、サーバーでは出さず、ブラウザで Cookie を見て出す
export default function AdminLink() {
  const visible = useSyncExternalStore(subscribe, hasAdminHint, () => false);
  if (!visible) return null;
  return (
    <li>
      <Link href="/admin" prefetch={false} className="hover:underline">
        管理画面
      </Link>
    </li>
  );
}
