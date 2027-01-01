import { describe, expect, it } from "vitest";
import {
  earliestScheduleDate,
  jstDateTimeLocalToIso,
  toJstDateTimeLocal,
} from "./jst";

describe("JST の日時", () => {
  it("ISO → datetime-local（JST）→ ISO", () => {
    expect(toJstDateTimeLocal("2026-12-31T22:30:00Z")).toBe("2027-01-01T07:30");
    expect(jstDateTimeLocalToIso("2027-01-01T07:30")).toBe(
      "2026-12-31T22:30:00.000Z",
    );
    expect(toJstDateTimeLocal(null)).toBe("");
    expect(jstDateTimeLocalToIso("")).toBeNull();
    expect(jstDateTimeLocalToIso("x")).toBeNull();
  });

  it("予約で選べる最初の日: 公開時刻の前なら当日、過ぎていたら翌日（JST）", () => {
    expect(
      earliestScheduleDate(new Date("2026-12-27T21:59:00Z"), "07:00"),
    ).toBe("2026-12-28"); // 6:59 JST
    expect(
      earliestScheduleDate(new Date("2026-12-27T22:00:00Z"), "07:00"),
    ).toBe("2026-12-29"); // 7:00 JST
    expect(
      earliestScheduleDate(new Date("2026-12-31T15:30:00Z"), "07:00"),
    ).toBe("2027-01-01"); // 0:30 JST
  });
});
