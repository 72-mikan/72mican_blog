"use client";

import { useEffect } from "react";

// 未保存の変更があるとき、タブを閉じる・再読み込みする前に確認を出す（設計/03 A-03・A-04）
export function useUnsavedChangesWarning(hasChanges: boolean) {
  useEffect(() => {
    if (!hasChanges) return;
    const handler = (e: BeforeUnloadEvent) => {
      e.preventDefault();
    };
    window.addEventListener("beforeunload", handler);
    return () => window.removeEventListener("beforeunload", handler);
  }, [hasChanges]);
}
