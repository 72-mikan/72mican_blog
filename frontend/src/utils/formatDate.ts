// 日時は JST で表示する（サーバーのタイムゾーンに左右されないよう、明示する）
const dateFormat = new Intl.DateTimeFormat("ja-JP", {
  timeZone: "Asia/Tokyo",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

const dateTimeFormat = new Intl.DateTimeFormat("ja-JP", {
  timeZone: "Asia/Tokyo",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
});

// formatDate は "2026/12/25" の形にする
export function formatDate(iso: string): string {
  return dateFormat.format(new Date(iso));
}

// formatDateTime は "2026/12/25 09:00" の形にする
export function formatDateTime(iso: string): string {
  return dateTimeFormat.format(new Date(iso));
}

// isoDate は <time dateTime> 用（JST の日付）
export function isoDate(iso: string): string {
  return formatDate(iso).replaceAll("/", "-");
}
