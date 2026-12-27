"use client";

import { Turnstile, type TurnstileInstance } from "@marsidev/react-turnstile";
import {
  useActionState,
  useEffect,
  useRef,
  useState,
  useTransition,
  type FormEvent,
} from "react";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { loginAction } from "../actions/loginAction";
import { initialLoginState } from "../actions/loginState";

type Props = { turnstileSiteKey: string };

// A-01 ログインのフォーム（Client Component）。送信は Server Action（useActionState）
export default function LoginForm({ turnstileSiteKey }: Props) {
  const [state, formAction] = useActionState(loginAction, initialLoginState);
  const [isPending, startTransition] = useTransition();
  const [turnstileToken, setTurnstileToken] = useState("");
  const [totpCode, setTotpCode] = useState("");
  const turnstileRef = useRef<TurnstileInstance>(null);

  // 失敗したら、認証コードを空にして Turnstile をやり直す（どちらも使い回せないため。設計/03 A-01）。
  // 結果が変わったときに描画の中で入力を戻す（effect の中で setState しない）
  const [handledState, setHandledState] = useState(state);
  if (state !== handledState) {
    setHandledState(state);
    if (state.status === "error") {
      setTotpCode("");
      setTurnstileToken("");
    }
  }
  // Turnstile のウィジェット（外部の仕組み）のやり直しは effect で行う
  useEffect(() => {
    if (state.status === "error") turnstileRef.current?.reset();
  }, [state]);

  // form の action ではなく onSubmit で送る（React がフォームを空にするのを避け、メールアドレスとパスワードを残すため）
  function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (isPending) return;
    const data = new FormData(e.currentTarget);
    data.set("turnstile_token", turnstileToken);
    startTransition(() => formAction(data));
  }

  const errors = state.fieldErrors ?? {};
  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-4" noValidate>
      {state.status === "error" && state.message && (
        <Alert variant="destructive">
          <AlertDescription>{state.message}</AlertDescription>
        </Alert>
      )}
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="email">メールアドレス</Label>
        <Input
          id="email"
          name="email"
          type="email"
          autoComplete="username"
          required
          maxLength={254}
          defaultValue={state.email}
          aria-invalid={errors.email ? true : undefined}
          aria-describedby={errors.email ? "email-error" : undefined}
        />
        {errors.email && <FieldError id="email-error" message={errors.email} />}
      </div>
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="password">パスワード</Label>
        <Input
          id="password"
          name="password"
          type="password"
          autoComplete="current-password"
          required
          maxLength={128}
          aria-invalid={errors.password ? true : undefined}
          aria-describedby={errors.password ? "password-error" : undefined}
        />
        {errors.password && (
          <FieldError id="password-error" message={errors.password} />
        )}
      </div>
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="totp_code">認証コード</Label>
        <Input
          id="totp_code"
          name="totp_code"
          inputMode="numeric"
          autoComplete="one-time-code"
          pattern="[0-9]{6}"
          maxLength={6}
          required
          value={totpCode}
          onChange={(e) => setTotpCode(e.target.value.replace(/[^0-9]/g, ""))}
          aria-invalid={errors.totp_code ? true : undefined}
          aria-describedby={errors.totp_code ? "totp-error" : "totp-help"}
        />
        {errors.totp_code ? (
          <FieldError id="totp-error" message={errors.totp_code} />
        ) : (
          <p id="totp-help" className="text-xs text-muted-foreground">
            認証アプリに表示されている 6 桁の数字
          </p>
        )}
      </div>
      <Turnstile
        ref={turnstileRef}
        siteKey={turnstileSiteKey}
        onSuccess={setTurnstileToken}
        onExpire={() => setTurnstileToken("")}
        onError={() => setTurnstileToken("")}
        options={{ language: "ja", size: "flexible" }}
      />
      {errors.turnstile_token && (
        <FieldError id="turnstile-error" message={errors.turnstile_token} />
      )}
      <Button type="submit" disabled={isPending || turnstileToken === ""}>
        {isPending ? "ログイン中…" : "ログイン"}
      </Button>
    </form>
  );
}

function FieldError({ id, message }: { id: string; message: string }) {
  return (
    <p id={id} className="text-sm text-destructive">
      {message}
    </p>
  );
}
