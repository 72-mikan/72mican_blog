"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { deleteTagAction, updateTagAction } from "@/actions/tags";
import ConfirmDialog from "@/components/ConfirmDialog";
import { Button } from "@/components/ui/button";
import { TableCell, TableRow } from "@/components/ui/table";
import type { AdminTagWithCount } from "@/types/adminPost";
import TagForm from "./TagForm";

export default function TagRow({ tag }: { tag: AdminTagWithCount }) {
  const router = useRouter();
  const [editing, setEditing] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const [error, setError] = useState<string>();
  const [isPending, startTransition] = useTransition();

  if (editing) {
    return (
      <TableRow>
        <TableCell colSpan={4}>
          <TagForm
            idPrefix={`tag-${tag.id}`}
            initial={{ name: tag.name, slug: tag.slug }}
            submitLabel="保存"
            onSubmit={(v) => updateTagAction(tag.id, v)}
            onDone={() => {
              setEditing(false);
              router.refresh();
            }}
            onCancel={() => setEditing(false)}
          />
        </TableCell>
      </TableRow>
    );
  }

  function remove() {
    startTransition(async () => {
      const res = await deleteTagAction(tag.id);
      if (!res.isSuccess) {
        setError(res.error.message);
        return;
      }
      router.refresh();
    });
  }

  return (
    <TableRow>
      <TableCell className="font-medium">{tag.name}</TableCell>
      <TableCell className="font-mono text-sm">{tag.slug}</TableCell>
      <TableCell className="text-right">{tag.post_count}</TableCell>
      <TableCell>
        <div className="flex justify-end gap-1">
          <Button size="sm" variant="outline" onClick={() => setEditing(true)}>
            編集
          </Button>
          <Button
            size="sm"
            variant="destructive"
            disabled={isPending}
            onClick={() => setConfirming(true)}
          >
            削除
          </Button>
        </div>
        {error && (
          <p role="alert" className="text-right text-xs text-destructive">
            {error}
          </p>
        )}
        <ConfirmDialog
          open={confirming}
          onOpenChange={setConfirming}
          title="タグを削除しますか？"
          description={`「${tag.name}」を削除します。${tag.post_count} 件の記事との紐づけも削除されます（記事は消えません）。`}
          confirmLabel="削除する"
          destructive
          onConfirm={remove}
        />
      </TableCell>
    </TableRow>
  );
}
