"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { deletePostAction } from "@/actions/posts";
import ConfirmDialog from "@/components/ConfirmDialog";
import { Button } from "@/components/ui/button";

type Props = { id: string; title: string; disabled?: boolean };

export default function DeletePostButton({ id, title, disabled }: Props) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [error, setError] = useState<string>();
  const [isPending, startTransition] = useTransition();

  function remove() {
    startTransition(async () => {
      const res = await deletePostAction(id);
      if (!res.isSuccess) {
        setError(res.error.message);
        return;
      }
      router.push("/admin");
    });
  }

  return (
    <>
      <Button
        type="button"
        variant="destructive"
        disabled={disabled || isPending}
        onClick={() => setOpen(true)}
      >
        削除
      </Button>
      {error && (
        <span role="alert" className="text-sm text-destructive">
          {error}
        </span>
      )}
      <ConfirmDialog
        open={open}
        onOpenChange={setOpen}
        title="記事を削除しますか？"
        description={`「${title}」を削除します。元に戻せません。`}
        confirmLabel="削除する"
        destructive
        onConfirm={remove}
      />
    </>
  );
}
