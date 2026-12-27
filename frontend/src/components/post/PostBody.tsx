// 記事の本文。Go が Markdown から変換し、サニタイズ（bluemonday）まで済ませた body_html を表示する。
// dangerouslySetInnerHTML を使うのはここだけ（設計/07 §1）。Markdown の変換ライブラリは Next.js に入れない。
type Props = { html: string };

export default function PostBody({ html }: Props) {
  return (
    <div className="post-body" dangerouslySetInnerHTML={{ __html: html }} />
  );
}
