// 想定内のエラーは throw せずに Result 型で返す（設計/08 §4「Result 型と Go のエラーの対応」）。

export type ErrorCode =
  | "VALIDATION_ERROR"
  | "UNAUTHENTICATED"
  | "INVALID_CREDENTIALS"
  | "NOT_FOUND"
  | "CONFLICT"
  | "PAYLOAD_TOO_LARGE"
  | "TOO_MANY_REQUESTS"
  | "INTERNAL_ERROR"
  | "NETWORK_ERROR";

// 入力値のエラー（項目ごと）。フォームの各項目の下に表示する
export type FieldError = { field: string; message: string };

export type SuccessResult<T> = { isSuccess: true; data: T };

export type ErrorResult = {
  isSuccess: false;
  error: {
    message: string;
    code: ErrorCode;
    statusCode?: number;
    details?: FieldError[];
  };
};

export type Result<T> = SuccessResult<T> | ErrorResult;

export function ok<T>(data: T): SuccessResult<T> {
  return { isSuccess: true, data };
}

export function err(
  code: ErrorCode,
  message: string,
  extra: { statusCode?: number; details?: FieldError[] } = {},
): ErrorResult {
  return { isSuccess: false, error: { code, message, ...extra } };
}
