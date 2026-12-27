import { describe, expect, it, vi } from "vitest";
import { hmacHex, signatureMessage } from "./hmac";
import { request, type RequestConfig } from "./request";

const secret = "b".repeat(64);
const now = new Date(1798380000000);

function setup(response: Response | Error) {
  const fetchMock = vi.fn<typeof fetch>(async () => {
    if (response instanceof Error) throw response;
    return response;
  });
  const config: RequestConfig = {
    baseUrl: "http://api:8080/",
    secret,
    fetch: fetchMock,
    now: () => now,
  };
  return { fetchMock, config };
}

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

describe("request", () => {
  it("署名・本文・ヘッダーを付けて送る", async () => {
    const { fetchMock, config } = setup(json(200, { data: { id: "1" } }));
    const body = { title: "タイトル", tag_ids: [] };
    const res = await request<{ data: { id: string } }>(
      "/api/v1/admin/posts?x=1",
      { method: "POST", body, sessionToken: "tok", clientIp: "203.0.113.1" },
      config,
    );
    expect(res).toEqual({ isSuccess: true, data: { data: { id: "1" } } });

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe("http://api:8080/api/v1/admin/posts?x=1");
    const headers = init?.headers as Record<string, string>;
    const sent = init?.body as string;
    expect(sent).toBe(JSON.stringify(body));
    expect(headers["X-Blog-Timestamp"]).toBe("1798380000");
    expect(headers["X-Blog-Signature"]).toBe(
      await hmacHex(
        secret,
        await signatureMessage(
          "1798380000",
          "POST",
          "/api/v1/admin/posts?x=1",
          sent,
        ),
      ),
    );
    expect(headers["Authorization"]).toBe("Bearer tok");
    expect(headers["X-Forwarded-Client-IP"]).toBe("203.0.113.1");
    expect(headers["Content-Type"]).toBe("application/json");
  });

  it("セッション付きは必ずキャッシュしない", async () => {
    const { fetchMock, config } = setup(json(200, {}));
    await request(
      "/api/v1/admin/posts",
      { sessionToken: "tok", cache: "force-cache", next: { tags: ["posts"] } },
      config,
    );
    const init = fetchMock.mock.calls[0][1] as RequestInit & { next?: unknown };
    expect(init.cache).toBe("no-store");
    expect(init.next).toBeUndefined();
  });

  it("公開系は指定したキャッシュとタグを使う。本文なしなら Content-Type を付けない", async () => {
    const { fetchMock, config } = setup(json(200, {}));
    await request(
      "/api/v1/posts",
      { cache: "force-cache", next: { tags: ["posts"] } },
      config,
    );
    const init = fetchMock.mock.calls[0][1] as RequestInit & {
      next?: { tags: string[] };
    };
    expect(init.cache).toBe("force-cache");
    expect(init.next).toEqual({ tags: ["posts"] });
    expect(init.body).toBeUndefined();
    expect(
      (init.headers as Record<string, string>)["Content-Type"],
    ).toBeUndefined();
    expect(
      (init.headers as Record<string, string>)["Authorization"],
    ).toBeUndefined();
  });

  it("204 は data が undefined の成功", async () => {
    const { config } = setup(new Response(null, { status: 204 }));
    expect(
      await request("/api/v1/admin/auth/logout", { method: "POST" }, config),
    ).toEqual({ isSuccess: true, data: undefined });
  });

  it("入力エラーは details を含めて返す", async () => {
    const details = [{ field: "slug", message: "形式が違います" }];
    const { config } = setup(
      json(400, { error: { code: "VALIDATION_ERROR", message: "x", details } }),
    );
    const res = await request(
      "/api/v1/admin/posts",
      { method: "POST", body: {} },
      config,
    );
    expect(res).toEqual({
      isSuccess: false,
      error: {
        code: "VALIDATION_ERROR",
        message: "入力内容に誤りがあります",
        statusCode: 400,
        details,
      },
    });
  });

  it.each([
    [401, "UNAUTHENTICATED", "UNAUTHENTICATED"],
    [401, "INVALID_CREDENTIALS", "INVALID_CREDENTIALS"],
    [404, "NOT_FOUND", "NOT_FOUND"],
    [409, "CONFLICT", "CONFLICT"],
    [429, "TOO_MANY_REQUESTS", "TOO_MANY_REQUESTS"],
    [401, "INVALID_SIGNATURE", "INTERNAL_ERROR"],
    [500, "INTERNAL_ERROR", "INTERNAL_ERROR"],
    [502, "", "INTERNAL_ERROR"],
  ])("%i %s → %s", async (status, goCode, want) => {
    const consoleError = vi
      .spyOn(console, "error")
      .mockImplementation(() => {});
    const goMessage = "Go の内部のメッセージ";
    const { config } = setup(
      goCode
        ? json(status, { error: { code: goCode, message: goMessage } })
        : new Response("Bad Gateway", { status }),
    );
    const res = await request("/api/v1/posts", {}, config);
    expect(res.isSuccess).toBe(false);
    if (!res.isSuccess) {
      expect(res.error.code).toBe(want);
      expect(res.error.statusCode).toBe(status);
      // Go のメッセージはそのまま画面に出さない
      expect(res.error.message).not.toBe(goMessage);
    }
    consoleError.mockRestore();
  });

  it("通信エラーは NETWORK_ERROR", async () => {
    const consoleError = vi
      .spyOn(console, "error")
      .mockImplementation(() => {});
    const { config } = setup(new TypeError("fetch failed"));
    const res = await request("/api/v1/posts", {}, config);
    expect(res).toMatchObject({
      isSuccess: false,
      error: { code: "NETWORK_ERROR" },
    });
    consoleError.mockRestore();
  });

  it("タイムアウトを設定する", async () => {
    const { fetchMock, config } = setup(json(200, {}));
    await request("/api/v1/posts", { timeoutMs: 1234 }, config);
    expect(fetchMock.mock.calls[0][1]?.signal).toBeInstanceOf(AbortSignal);
  });

  it("成功でも JSON でなければ INTERNAL_ERROR", async () => {
    const consoleError = vi
      .spyOn(console, "error")
      .mockImplementation(() => {});
    const { config } = setup(new Response("not json", { status: 200 }));
    const res = await request("/api/v1/posts", {}, config);
    expect(res).toMatchObject({
      isSuccess: false,
      error: { code: "INTERNAL_ERROR" },
    });
    consoleError.mockRestore();
  });
});
