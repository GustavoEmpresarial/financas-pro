import { describe, it, expect, vi, beforeEach } from "vitest";
import { renderHook, waitFor, act } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";

const { API, toast } = vi.hoisted(() => ({
  API: {
    get: vi.fn(),
    post: vi.fn(),
    del: vi.fn(),
  },
  toast: { success: vi.fn(), error: vi.fn() },
}));

vi.mock("@/shared/services/api", () => ({ API }));
vi.mock("@/features/auth/hooks/useAuth", () => ({
  useAuth: () => ({ user: { id: "u1" } }),
}));
vi.mock("sonner", () => ({ toast }));

import { useTransfers } from "@/features/transfers/hooks/useTransfers";

function wrapper({ children }: { children: ReactNode }) {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return <QueryClientProvider client={qc}>{children}</QueryClientProvider>;
}

describe("useTransfers", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    API.get.mockResolvedValue({
      data: [
        {
          id: "t1",
          fromAccountId: "a1",
          toAccountId: "a2",
          amount: 100,
          date: "2026-01-10",
          description: "pix",
          fee: 0,
          fromAccount: { name: "Corrente", color: "#000" },
          toAccount: { name: "Poupança", color: null },
        },
      ],
    });
    API.post.mockResolvedValue({ ok: true });
    API.del.mockResolvedValue({ ok: true });
  });

  it("mapeia data da API com fromAccount/toAccount", async () => {
    const { result } = renderHook(() => useTransfers(), { wrapper });
    await waitFor(() => expect(result.current.data).toHaveLength(1));
    expect(result.current.data[0].fromAccount?.name).toBe("Corrente");
    expect(result.current.data[0].toAccount?.name).toBe("Poupança");
    expect(API.get).toHaveBeenCalledWith("/transfers");
  });

  it("addTransfer envia TransferInput e toast de sucesso", async () => {
    const { result } = renderHook(() => useTransfers(), { wrapper });
    await waitFor(() => expect(result.current.data).toBeDefined());
    const input = {
      fromAccountId: "a1",
      toAccountId: "a2",
      amount: 50,
      date: "2026-03-01",
      description: "teste",
      fee: 1.5,
    };
    await act(async () => {
      await result.current.addTransfer.mutateAsync(input);
    });
    expect(API.post).toHaveBeenCalledWith("/transfers", input);
    expect(toast.success).toHaveBeenCalled();
  });

  it("deleteTransfer e onError", async () => {
    const { result } = renderHook(() => useTransfers(), { wrapper });
    await waitFor(() => expect(result.current.data).toBeDefined());
    await act(async () => {
      await result.current.deleteTransfer.mutateAsync("t1");
    });
    expect(API.del).toHaveBeenCalledWith("/transfers/t1");

    API.post.mockRejectedValueOnce(new Error("saldo insuficiente"));
    await act(async () => {
      try {
        await result.current.addTransfer.mutateAsync({
          fromAccountId: "a1",
          toAccountId: "a2",
          amount: 999,
          date: "2026-03-01",
        });
      } catch {
        /* expected */
      }
    });
    expect(toast.error).toHaveBeenCalledWith("saldo insuficiente");
  });
});
