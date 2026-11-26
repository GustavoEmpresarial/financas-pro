import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";

const fetchMock = vi.fn().mockResolvedValue({ ok: true });
vi.stubGlobal("fetch", fetchMock);

describe("errorReporter — handlers extras", () => {
  beforeEach(() => {
    fetchMock.mockClear();
    localStorage.clear();
    sessionStorage.clear();
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.resetModules();
  });

  it("reportBoundaryError manda level fatal com componentStack", async () => {
    const { reportBoundaryError } = await import("@/shared/services/errorReporter");
    reportBoundaryError(new Error("crash de render"), "in Component");
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const body = JSON.parse((fetchMock.mock.calls[0][1] as RequestInit).body as string);
    expect(body.level).toBe("fatal");
    expect(body.context.componentStack).toBe("in Component");
  });

  it("reportBoundaryError sem componentStack omite o campo", async () => {
    const { reportBoundaryError } = await import("@/shared/services/errorReporter");
    reportBoundaryError(new Error("crash"), null);
    const body = JSON.parse((fetchMock.mock.calls[0][1] as RequestInit).body as string);
    expect(body.context.componentStack).toBeUndefined();
  });

  it("installGlobalErrorHandlers captura error e unhandledrejection", async () => {
    const { installGlobalErrorHandlers } = await import("@/shared/services/errorReporter");
    installGlobalErrorHandlers();

    window.dispatchEvent(
      new ErrorEvent("error", { message: "async boom", filename: "a.js", lineno: 1, colno: 2 }),
    );
    expect(fetchMock).toHaveBeenCalled();
    let body = JSON.parse((fetchMock.mock.calls.at(-1)![1] as RequestInit).body as string);
    expect(body.message).toBe("async boom");

    fetchMock.mockClear();
    const rejErr = new Event("unhandledrejection") as Event & { reason: unknown };
    rejErr.reason = new Error("rej");
    window.dispatchEvent(rejErr);
    body = JSON.parse((fetchMock.mock.calls[0][1] as RequestInit).body as string);
    expect(body.message).toBe("rej");
    expect(body.context.unhandledRejection).toBe(true);

    fetchMock.mockClear();
    const rejStr = new Event("unhandledrejection") as Event & { reason: unknown };
    rejStr.reason = "string-reason";
    window.dispatchEvent(rejStr);
    body = JSON.parse((fetchMock.mock.calls[0][1] as RequestInit).body as string);
    expect(body.message).toContain("string-reason");
  });

  it("vite:preloadError recarrega uma vez e depois para", async () => {
    const reload = vi.fn();
    Object.defineProperty(window, "location", {
      configurable: true,
      value: { ...window.location, reload, pathname: "/" },
    });

    const { installGlobalErrorHandlers } = await import("@/shared/services/errorReporter");
    installGlobalErrorHandlers();

    const ev1 = new Event("vite:preloadError");
    const prevent = vi.spyOn(ev1, "preventDefault");
    window.dispatchEvent(ev1);
    expect(sessionStorage.getItem("financaspro_chunk_reload")).toBe("1");
    expect(reload).toHaveBeenCalledTimes(1);
    expect(prevent).toHaveBeenCalled();

    reload.mockClear();
    window.dispatchEvent(new Event("vite:preloadError"));
    expect(reload).not.toHaveBeenCalled();

    // load limpa o guard apos 5s
    window.dispatchEvent(new Event("load"));
    vi.advanceTimersByTime(5_000);
    expect(sessionStorage.getItem("financaspro_chunk_reload")).toBeNull();
  });

  it("reportError aceita valor nao-Error", async () => {
    const { reportError } = await import("@/shared/services/errorReporter");
    reportError("texto puro", { extra: 1 });
    const body = JSON.parse((fetchMock.mock.calls[0][1] as RequestInit).body as string);
    expect(body.message).toBe("texto puro");
    expect(body.context.extra).toBe(1);
  });
});
