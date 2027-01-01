import type { Metadata } from "next";
import { Suspense } from "react";
import NewTagForm from "./components/NewTagForm";
import TagTable from "./components/TagTable";

export const metadata: Metadata = { title: "タグ" };

// A-05 タグ管理
export default function TagsAdminPage() {
  return (
    <div className="flex max-w-3xl flex-col gap-6">
      <h1 className="text-2xl font-bold">タグ</h1>
      <section className="rounded-lg border p-4">
        <h2 className="mb-3 text-sm font-medium">タグを追加</h2>
        <NewTagForm />
      </section>
      <Suspense
        fallback={<div className="h-40 animate-pulse rounded bg-muted" />}
      >
        <TagTable />
      </Suspense>
    </div>
  );
}
