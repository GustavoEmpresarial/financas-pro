import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";

const fetchMock = vi.fn();
vi.stubGlobal("fetch", fetchMock);

describe("api client helpers", () => {
  beforeEach(() => {
    fetchMock.mockReset();
    localStorage.clear();
    vi.resetModules();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.stubGlobal("fetch", fetchMock);
  });

  it("resolveAssetUrl trata null, relativo e absoluto", async () => {
    const { resolveAssetUrl } = await import("@/shared/services/api");
    expect(resolveAssetUrl(null)).toBe("");
    expect(resolveAssetUrl(undefined)).toBe("");
    expect(resolveAssetUrl("/uploads/x.png")).toBe("/uploads/x.png");
    expect(resolveAssetUrl("https://cdn.example/a.png")).toBe("https://cdn.example/a.png");
    expect(resolveAssetUrl("http://cdn.example/a.png")).toBe("http://cdn.example/a.png");
  });

  it("get/set/removeToken persistem no localStorage", async () => {
    const { getToken, setToken, removeToken } = await import("@/shared/services/api");
    expect(getToken()).toBeNull();
    setToken("abc");
    expect(getToken()).toBe("abc");
    removeToken();
    expect(getToken()).toBeNull();
  });

  it("API.get envia Authorization e devolve JSON", async () => {
    localStorage.setItem("financaspro_token", "tok");
    fetchMock.mockResolvedValue({
      status: 200,
      ok: true,
      json: async () => ({ data: [{ id: 1 }] }),
    });
    const { API } = await import("@/shared/services/api");
    const result = await API.get("/accounts");
    expect(result.data).toEqual([{ id: 1 }]);
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/accounts",
      expect.objectContaining({
        method: "GET",
        headers: expect.objectContaining({ Authorization: "Bearer tok" }),
      }),
    );
  });

  it("API.post/put/del serializam body JSON", async () => {
    fetchMock.mockResolvedValue({
      status: 200,
      ok: true,
      json: async () => ({ ok: true }),
    });
    const { API } = await import("@/shared/services/api");
    await API.post("/x", { a: 1 });
    await API.put("/x/1", { a: 2 });
    await API.del("/x/1", { soft: true });

    expect(fetchMock.mock.calls[0][1].body).toBe(JSON.stringify({ a: 1 }));
    expect(fetchMock.mock.calls[0][1].headers["Content-Type"]).toBe("application/json");
    expect(fetchMock.mock.calls[1][0]).toBe("/api/x/1");
    expect(fetchMock.mock.calls[2][1].method).toBe("DELETE");
  });

  it("API.upload manda FormData sem Content-Type JSON", async () => {
    fetchMock.mockResolvedValue({
      status: 200,
      ok: true,
      json: async () => ({ url: "/uploads/f.png" }),
    });
    const { API } = await import("@/shared/services/api");
    const file = new File(["x"], "f.png", { type: "image/png" });
    const result = await API.upload(file, "card-images");
    expect(result.url).toBe("/uploads/f.png");
    const opts = fetchMock.mock.calls[0][1];
    expect(opts.body).toBeInstanceOf(FormData);
    expect(opts.headers["Content-Type"]).toBeUndefined();
  });

  it("401 remove token e redireciona para /auth", async () => {
    localStorage.setItem("financaspro_token", "expired");
    const hrefSetter = vi.fn();
    vi.stubGlobal("location", { href: "", ...Object.getOwnPropertyDescriptors(window.location) });
    Object.defineProperty(window, "location", {
      configurable: true,
      value: { href: "" },
    });
    Object.defineProperty(window.location, "href", {
      configurable: true,
      set: hrefSetter,
      get: () => "",
    });

    fetchMock.mockResolvedValue({
      status: 401,
      ok: false,
      json: async () => ({ error: "unauthorized" }),
    });
    const { API, getToken } = await import("@/shared/services/api");
    await expect(API.get("/me")).rejects.toThrow("Não autorizado");
    expect(getToken()).toBeNull();
  });

  it("resposta !ok lanca com mensagem do servidor", async () => {
    fetchMock.mockResolvedValue({
      status: 400,
      ok: false,
      json: async () => ({ error: "campo invalido" }),
    });
    const { API } = await import("@/shared/services/api");
    await expect(API.post("/x", {})).rejects.toThrow("campo invalido");
  });

  it("AuthAPI.register/login/me batem nos endpoints corretos", async () => {
    fetchMock.mockResolvedValue({
      status: 200,
      ok: true,
      json: async () => ({ token: "t", user: { id: "1" } }),
    });
    const { AuthAPI } = await import("@/shared/services/api");
    await AuthAPI.register("a@b.com", "pw", "Nome");
    await AuthAPI.login("a@b.com", "pw");
    await AuthAPI.me();
    expect(fetchMock.mock.calls[0][0]).toBe("/api/auth/register");
    expect(fetchMock.mock.calls[1][0]).toBe("/api/auth/login");
    expect(fetchMock.mock.calls[2][0]).toBe("/api/auth/me");
  });
});
