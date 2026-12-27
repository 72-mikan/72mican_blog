import { describe, expect, it } from "vitest";
import { postFormSchema, type PostFormValues } from "./postFormSchema";

const valid: PostFormValues = {
  title: "タイトル",
  slug: "hello-world",
  excerpt: "",
  body_markdown: "本文",
  tag_ids: [],
  has_promotion: false,
  status: "draft",
  scheduled_date: "",
  published_at: "",
};

function fieldOf(values: Partial<PostFormValues>) {
  const r = postFormSchema.safeParse({ ...valid, ...values });
  return r.success ? null : r.error.issues.map((i) => i.path[0]);
}

describe("postFormSchema", () => {
  it("正しい入力を受け付ける", () => {
    expect(fieldOf({})).toBeNull();
    expect(
      fieldOf({ status: "scheduled", scheduled_date: "2027-01-01" }),
    ).toBeNull();
    expect(
      fieldOf({ status: "published", published_at: "2026-12-25T09:00" }),
    ).toBeNull();
  });

  it.each<[string, Partial<PostFormValues>, string]>([
    ["タイトルが空", { title: "  " }, "title"],
    ["タイトルが長い", { title: "あ".repeat(201) }, "title"],
    ["スラッグの形式", { slug: "Hello_World" }, "slug"],
    ["スラッグが空", { slug: "" }, "slug"],
    ["概要が長い", { excerpt: "あ".repeat(301) }, "excerpt"],
    ["本文が空", { body_markdown: "" }, "body_markdown"],
    ["本文が長い", { body_markdown: "a".repeat(100_001) }, "body_markdown"],
    [
      "タグが多い",
      { tag_ids: Array.from({ length: 11 }, (_, i) => String(i)) },
      "tag_ids",
    ],
    [
      "予約日なしの予約",
      { status: "scheduled", scheduled_date: "" },
      "scheduled_date",
    ],
    [
      "公開日時の形式",
      { status: "published", published_at: "2026/12/25" },
      "published_at",
    ],
  ])("%s はエラー", (_name, values, field) => {
    expect(fieldOf(values)).toContain(field);
  });
});
