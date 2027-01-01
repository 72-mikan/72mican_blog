import Link from "next/link";
import { fetchAdminPosts } from "@/apis/adminPosts.server";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { requireAdmin } from "@/lib/auth";
import type { PostStatus } from "@/types/adminPost";
import { formatDateTime } from "@/utils/formatDate";
import Pagination from "../../../(public)/components/Pagination";
import PostRowActions from "./PostRowActions";
import StatusBadge from "./StatusBadge";

type Props = { status?: PostStatus; page: number };

export default async function PostTable({ status, page }: Props) {
  const { token } = await requireAdmin();
  const res = await fetchAdminPosts(token, { status, page });
  if (!res.isSuccess) {
    return (
      <p role="alert" className="text-destructive">
        記事を読み込めませんでした。時間をおいて再度お試しください。
      </p>
    );
  }
  const { data: posts, meta } = res.data;
  if (posts.length === 0) {
    return <p className="py-8 text-muted-foreground">記事がありません。</p>;
  }
  const hrefFor = (p: number) => {
    const q = new URLSearchParams();
    if (status) q.set("status", status);
    if (p > 1) q.set("page", String(p));
    const s = q.toString();
    return s ? `/admin?${s}` : "/admin";
  };
  return (
    <>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>タイトル</TableHead>
            <TableHead>ステータス</TableHead>
            <TableHead>公開日時</TableHead>
            <TableHead>更新日時</TableHead>
            <TableHead className="text-right">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {posts.map((post) => (
            <TableRow key={post.id}>
              <TableCell className="max-w-xs truncate font-medium whitespace-normal">
                <Link
                  href={`/admin/posts/${post.id}/edit`}
                  className="hover:underline"
                >
                  {post.title}
                </Link>
              </TableCell>
              <TableCell>
                <StatusBadge status={post.status} />
              </TableCell>
              <TableCell className="text-sm whitespace-nowrap">
                {post.published_at
                  ? `${post.status === "scheduled" ? "予約: " : ""}${formatDateTime(post.published_at)}`
                  : "—"}
              </TableCell>
              <TableCell className="text-sm whitespace-nowrap">
                {formatDateTime(post.updated_at)}
              </TableCell>
              <TableCell>
                <PostRowActions post={post} />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
      <Pagination
        page={meta.page}
        totalPages={meta.total_pages}
        hrefFor={hrefFor}
      />
    </>
  );
}
