import { fetchAdminTags } from "@/apis/adminTags.server";
import {
  Table,
  TableBody,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { requireAdmin } from "@/lib/auth";
import TagRow from "./TagRow";

export default async function TagTable() {
  const { token } = await requireAdmin();
  const res = await fetchAdminTags(token);
  if (!res.isSuccess) {
    return (
      <p role="alert" className="text-destructive">
        タグを読み込めませんでした。時間をおいて再度お試しください。
      </p>
    );
  }
  if (res.data.length === 0)
    return <p className="text-muted-foreground">タグがありません。</p>;
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>タグ名</TableHead>
          <TableHead>スラッグ</TableHead>
          <TableHead className="text-right">記事数</TableHead>
          <TableHead className="text-right">操作</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {res.data.map((tag) => (
          <TagRow key={tag.id} tag={tag} />
        ))}
      </TableBody>
    </Table>
  );
}
