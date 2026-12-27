"use client";

import { useRouter } from "next/navigation";
import { createTagAction } from "@/actions/tags";
import TagForm from "./TagForm";

export default function NewTagForm() {
  const router = useRouter();
  return (
    <TagForm
      idPrefix="new-tag"
      submitLabel="追加"
      onSubmit={createTagAction}
      onDone={() => router.refresh()}
    />
  );
}
