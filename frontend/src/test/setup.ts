import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";

// Vitest の globals を使っていないので、テストごとの後片付けを自分で登録する
afterEach(() => {
  cleanup();
});
