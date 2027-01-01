import Link from "next/link";

type Props = {
  page: number;
  totalPages: number;
  // ページ番号から URL を作る（1 ページ目は / や /tags/go）
  hrefFor: (page: number) => string;
};

export default function Pagination({ page, totalPages, hrefFor }: Props) {
  if (totalPages <= 1) return null;
  const pages = Array.from({ length: totalPages }, (_, i) => i + 1);
  const linkClass = "rounded px-3 py-1 hover:bg-accent";
  return (
    <nav
      aria-label="ページ送り"
      className="flex items-center justify-center gap-1 py-8"
    >
      {page > 1 && (
        <Link href={hrefFor(page - 1)} className={linkClass} rel="prev">
          前へ
        </Link>
      )}
      {pages.map((p) =>
        p === page ? (
          <span
            key={p}
            aria-current="page"
            className="rounded bg-primary px-3 py-1 text-primary-foreground"
          >
            {p}
          </span>
        ) : (
          <Link key={p} href={hrefFor(p)} className={linkClass}>
            {p}
          </Link>
        ),
      )}
      {page < totalPages && (
        <Link href={hrefFor(page + 1)} className={linkClass} rel="next">
          次へ
        </Link>
      )}
    </nav>
  );
}
