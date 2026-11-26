import { describe, it, expect, vi, beforeEach } from "vitest";
import { renderHook, waitFor, act } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";

const { API, toast } = vi.hoisted(() => ({
  API: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    del: vi.fn(),
    upload: vi.fn(),
  },
  toast: { success: vi.fn(), error: vi.fn() },
}));

vi.mock("@/shared/services/api", () => ({ API }));
vi.mock("@/features/auth/hooks/useAuth", () => ({
  useAuth: () => ({ user: { id: "u1" } }),
}));
vi.mock("sonner", () => ({ toast }));

import { useAltInvestments } from "@/features/alt-investments/hooks/useAltInvestments";

function wrapper({ children }: { children: ReactNode }) {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return <QueryClientProvider client={qc}>{children}</QueryClientProvider>;
}

const inv = { id: "i1", name: "FII", investedAmount: 100, currentValue: 110, isActive: true };

describe("useAltInvestments", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    API.get.mockImplementation((path: string) => {
      if (path === "/alt-investments") return Promise.resolve({ data: [inv] });
      if (path.includes("/earnings")) return Promise.resolve({ data: [{ id: "e1", investmentId: "i1", amount: 10, type: "dividend", date: "2026-01-01" }] });
      return Promise.resolve({ data: [] });
    });
    API.post.mockResolvedValue({ data: {} });
    API.put.mockResolvedValue({ ok: true });
    API.del.mockResolvedValue({ ok: true });
    API.upload.mockResolvedValue({ url: "/uploads/logo.png" });
  });

  it("carrega investments e earnings via API", async () => {
    const { result } = renderHook(() => useAltInvestments(), { wrapper });
    await waitFor(() => expect(result.current.investments).toHaveLength(1));
    await waitFor(() => expect(result.current.earnings).toHaveLength(1));
    expect(API.get).toHaveBeenCalledWith("/alt-investments");
    expect(API.get).toHaveBeenCalledWith("/alt-investments/i1/earnings");
  });

  it("earnings parcial: toast de falha parcial e mantém os que passaram", async () => {
    API.get.mockImplementation((path: string) => {
      if (path === "/alt-investments") {
        return Promise.resolve({
          data: [inv, { ...inv, id: "i2", name: "Outro" }],
        });
      }
      if (path.includes("i1/earnings")) return Promise.resolve({ data: [{ id: "e1", investmentId: "i1", amount: 1, type: "x", date: "2026-01-01" }] });
      return Promise.reject(new Error("boom"));
    });
    const { result } = renderHook(() => useAltInvestments(), { wrapper });
    await waitFor(() => expect(result.current.investments).toHaveLength(2));
    await waitFor(() => expect(result.current.earnings).toHaveLength(1));
    expect(toast.error).toHaveBeenCalled();
  });

  it("mutations mapeiam campos e uploadLogo devolve url", async () => {
    const { result } = renderHook(() => useAltInvestments(), { wrapper });
    await waitFor(() => expect(result.current.investments.length).toBeGreaterThan(0));

    await act(async () => {
      await result.current.addInvestment.mutateAsync({ name: "Novo", investedAmount: 1, currentValue: 1 });
    });
    expect(API.post).toHaveBeenCalledWith("/alt-investments", expect.objectContaining({ name: "Novo" }));

    await act(async () => {
      await result.current.updateInvestment.mutateAsync({ id: "i1", name: "Up" });
    });
    expect(API.put).toHaveBeenCalledWith("/alt-investments/i1", { name: "Up" });

    await act(async () => {
      await result.current.deleteInvestment.mutateAsync("i1");
    });
    expect(API.del).toHaveBeenCalledWith("/alt-investments/i1");

    await act(async () => {
      await result.current.addEarning.mutateAsync({ investmentId: "i1", amount: 5, date: "2026-02-01" });
    });
    expect(API.post).toHaveBeenCalledWith("/alt-investments/i1/earnings", {
      type: "appreciation",
      amount: 5,
      date: "2026-02-01",
      notes: null,
    });

    await act(async () => {
      await result.current.updateEarning.mutateAsync({ id: "e1", amount: 9, date: "2026-02-02", type: "dividend" });
    });
    expect(API.put).toHaveBeenCalledWith("/alt-investments/earnings/e1", {
      amount: 9,
      date: "2026-02-02",
      notes: null,
      type: "dividend",
    });

    await act(async () => {
      await result.current.deleteEarning.mutateAsync("e1");
    });
    expect(API.del).toHaveBeenCalledWith("/alt-investments/earnings/e1");

    const url = await result.current.uploadLogo(new File(["x"], "l.png"));
    expect(url).toBe("/uploads/logo.png");
    expect(API.upload).toHaveBeenCalledWith(expect.any(File), "investment-logos");
  });

  it("onError das mutations mostra toast", async () => {
    API.post.mockRejectedValueOnce(new Error("falhou"));
    const { result } = renderHook(() => useAltInvestments(), { wrapper });
    await waitFor(() => expect(result.current.investments).toBeDefined());
    await act(async () => {
      try {
        await result.current.addInvestment.mutateAsync({ name: "X" });
      } catch {
        /* expected */
      }
    });
    expect(toast.error).toHaveBeenCalledWith("falhou");
  });
});
