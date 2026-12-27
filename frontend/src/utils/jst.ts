// 管理画面の日時は JST で入力・表示し、送信時に UTC（ISO 8601）にする（設計/03 A-03）
const JST_OFFSET_MS = 9 * 60 * 60 * 1000;

function jstParts(date: Date) {
  const d = new Date(date.getTime() + JST_OFFSET_MS);
  return {
    y: d.getUTCFullYear(),
    mo: String(d.getUTCMonth() + 1).padStart(2, "0"),
    d: String(d.getUTCDate()).padStart(2, "0"),
    h: String(d.getUTCHours()).padStart(2, "0"),
    mi: String(d.getUTCMinutes()).padStart(2, "0"),
  };
}

// toJstDateTimeLocal は ISO の日時を <input type="datetime-local"> の値（JST）にする
export function toJstDateTimeLocal(iso: string | null | undefined): string {
  if (!iso) return "";
  const p = jstParts(new Date(iso));
  return `${p.y}-${p.mo}-${p.d}T${p.h}:${p.mi}`;
}

// jstDateTimeLocalToIso は datetime-local の値（JST）を UTC の ISO にする。空なら null
export function jstDateTimeLocalToIso(value: string): string | null {
  if (!value) return null;
  const date = new Date(`${value}:00+09:00`);
  return Number.isNaN(date.getTime()) ? null : date.toISOString();
}

// earliestScheduleDate は予約で選べる最初の日（JST）。公開時刻を過ぎていたら翌日から（設計/01 §3.3）
export function earliestScheduleDate(now: Date, publishTime: string): string {
  const [h, m] = publishTime.split(":").map(Number);
  const p = jstParts(now);
  const passed = Number(p.h) * 60 + Number(p.mi) >= h * 60 + m;
  const day = passed ? new Date(now.getTime() + 24 * 60 * 60 * 1000) : now;
  const q = jstParts(day);
  return `${q.y}-${q.mo}-${q.d}`;
}
