import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { renderHook, waitFor, act } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";

const { API } = vi.hoisted(() => ({
  API: {
    get: vi.fn(),
    put: vi.fn(),
    upload: vi.fn(),
    post: vi.fn(),
    del: vi.fn(),
  },
}));

vi.mock("@/shared/services/api", () => ({ API }));
vi.mock("@/features/auth/hooks/useAuth", () => ({
  useAuth: () => ({ user: { id: "u1" } }),
}));
vi.mock("sonner", () => ({
  toast: { success: vi.fn(), error: vi.fn() },
}));

import { useCurrency } from "@/shared/hooks/useCurrency";
import { useIsMobile } from "@/shared/hooks/use-mobile";
import { useRecordHistory } from "@/shared/hooks/useAudit";
import { useErrorReports } from "@/features/diagnostics/hooks/useErrorReports";
import { useCreditCards } from "@/features/credit-cards/hooks/useCreditCards";
import { useCategories } from "@/features/categories/hooks/useCategories";

function makeWrapper() {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={qc}>{children}</QueryClientProvider>
  );
}

describe("useCurrency", () => {
  it("format e formatCompact cobrem faixas", () => {
    const { result } = renderHook(() => useCurrency());
    expect(result.current.format(1234.5)).toMatch(/1\.234,50/);
    expect(result.current.format(0)).toMatch(/0,00/);
    expect(result.current.formatCompact(2_500_000)).toBe("R$2.5M");
    expect(result.current.formatCompact(-1500)).toBe("R$-2k");
    expect(result.current.formatCompact(50)).toBe("R$50");
    expect(result.current.convert(10)).toBe(10);
    expect(result.current.symbol).toBe("R$");
    result.current.setMode();
    result.current.toggleMode();
    result.current.setCustomRate(2);
  });
});

describe("useIsMobile", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("reflete largura da janela e listener de change", () => {
    let listener: (() => void) | undefined;
    const mql = {
      addEventListener: (_: string, fn: () => void) => {
        listener = fn;
      },
      removeEventListener: vi.fn(),
    };
    vi.stubGlobal("matchMedia", vi.fn(() => mql));
    Object.defineProperty(window, "innerWidth", { configurable: true, value: 500, writable: true });

    const { result } = renderHook(() => useIsMobile());
    expect(result.current).toBe(true);

    Object.defineProperty(window, "innerWidth", { configurable: true, value: 1024, writable: true });
    act(() => listener?.());
    expect(result.current).toBe(false);
  });
});

describe("useRecordHistory / useErrorReports / useCreditCards / useCategories", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    API.get.mockResolvedValue({ data: [] });
    API.put.mockResolvedValue({ ok: true });
    API.upload.mockResolvedValue({ url: "/uploads/c.png" });
  });

  it("useRecordHistory busca audit quando table+recordId", async () => {
    API.get.mockResolvedValue({ data: [{ id: "a1", action: "update" }] });
    const { result } = renderHook(() => useRecordHistory("transfers", "t1"), {
      wrapper: makeWrapper(),
    });
    await waitFor(() => expect(result.current.data).toHaveLength(1));
    expect(API.get).toHaveBeenCalledWith("/audit/transfers/t1");
  });

  it("useErrorReports monta query com e sem source", async () => {
    API.get.mockResolvedValue({ data: [{ id: "e1", message: "x" }] });
    const { result, rerender } = renderHook(
      ({ source }: { source?: "server" | "client" }) => useErrorReports(source),
      { wrapper: makeWrapper(), initialProps: { source: undefined as "server" | "client" | undefined } },
    );
    await waitFor(() => expect(result.current.data).toHaveLength(1));
    expect(API.get).toHaveBeenCalledWith("/diagnostics/errors");

    rerender({ source: "client" });
    await waitFor(() =>
      expect(API.get).toHaveBeenCalledWith("/diagnostics/errors?source=client"),
    );
  });

  it("uploadCardImage faz upload + put image_url", async () => {
    const { result } = renderHook(() => useCreditCards(), { wrapper: makeWrapper() });
    await waitFor(() => expect(result.current.data).toEqual([]));
    const url = await result.current.uploadCardImage("c1", new File(["x"], "c.png"));
    expect(url).toBe("/uploads/c.png");
    expect(API.upload).toHaveBeenCalledWith(expect.any(File), "card-images");
    expect(API.put).toHaveBeenCalledWith("/credit-cards/c1", { image_url: "/uploads/c.png" });
  });

  it("uploadCardImage propaga erro", async () => {
    API.upload.mockRejectedValueOnce(new Error("falha upload"));
    const { result } = renderHook(() => useCreditCards(), { wrapper: makeWrapper() });
    await waitFor(() => expect(result.current.data).toEqual([]));
    await expect(result.current.uploadCardImage("c1", new File(["x"], "c.png"))).rejects.toThrow(
      "falha upload",
    );
  });

  it("useCategories filtra parents/expense/income e subcategoriesOf", async () => {
    API.get.mockResolvedValue({
      data: [
        { id: "p1", name: "Moradia", type: "expense", parentId: null },
        { id: "p2", name: "Salário", type: "income", parentId: null },
        { id: "c1", name: "Aluguel", type: "expense", parentId: "p1" },
      ],
    });
    const { result } = renderHook(() => useCategories(), { wrapper: makeWrapper() });
    await waitFor(() => expect(result.current.data).toHaveLength(3));
    expect(result.current.parents).toHaveLength(2);
    expect(result.current.expenseCategories.map((c) => c.id)).toEqual(["p1"]);
    expect(result.current.incomeCategories.map((c) => c.id)).toEqual(["p2"]);
    expect(result.current.subcategoriesOf("p1").map((c) => c.id)).toEqual(["c1"]);
    expect(result.current.subcategoriesOf(null)).toEqual([]);
  });
});
