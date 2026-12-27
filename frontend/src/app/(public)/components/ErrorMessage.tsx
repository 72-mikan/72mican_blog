type Props = { message: string };

// 画面の一部だけに出すエラー表示（画面全体はエラーにしない。設計/08 §4）
export default function ErrorMessage({ message }: Props) {
  return (
    <p
      role="alert"
      className="rounded border border-destructive/40 bg-destructive/5 p-4 text-sm text-destructive"
    >
      {message}
    </p>
  );
}
