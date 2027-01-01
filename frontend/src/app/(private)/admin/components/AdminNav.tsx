import Link from "next/link";
import { logoutAction } from "@/actions/auth";
import { Button } from "@/components/ui/button";

type Props = { displayName: string };

const links = [
  { href: "/admin", label: "記事" },
  { href: "/admin/posts/new", label: "新規作成" },
  { href: "/admin/tags", label: "タグ" },
] as const;

export default function AdminNav({ displayName }: Props) {
  return (
    <aside className="border-b bg-muted/40 md:w-56 md:border-r md:border-b-0">
      <div className="flex flex-col gap-4 p-4">
        <Link href="/admin" className="font-bold">
          管理画面
        </Link>
        <nav aria-label="管理メニュー">
          <ul className="flex flex-wrap gap-2 md:flex-col md:gap-1">
            {links.map((l) => (
              <li key={l.href}>
                <Link
                  href={l.href}
                  className="block rounded px-2 py-1 text-sm hover:bg-accent"
                >
                  {l.label}
                </Link>
              </li>
            ))}
            <li>
              <Link
                href="/"
                className="block rounded px-2 py-1 text-sm hover:bg-accent"
              >
                公開側を見る
              </Link>
            </li>
          </ul>
        </nav>
        <div className="flex items-center justify-between gap-2 text-sm text-muted-foreground md:flex-col md:items-start">
          <span>{displayName}</span>
          <form action={logoutAction}>
            <Button type="submit" variant="outline" size="sm">
              ログアウト
            </Button>
          </form>
        </div>
      </div>
    </aside>
  );
}
