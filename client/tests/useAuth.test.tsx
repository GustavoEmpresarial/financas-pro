import { describe, it, expect, vi, beforeEach } from "vitest";
import { renderHook, act, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";

const register = vi.fn();
const login = vi.fn();
const getToken = vi.fn();
const setToken = vi.fn();
const removeToken = vi.fn();

vi.mock("@/shared/services/api", () => ({
  AuthAPI: {
    register: (...a: unknown[]) => register(...a),
    login: (...a: unknown[]) => login(...a),
    me: vi.fn(),
  },
  getToken: () => getToken(),
  setToken: (t: string) => setToken(t),
  removeToken: () => removeToken(),
}));

function makeJwt(payload: object) {
  const body = btoa(JSON.stringify(payload));
  return `hdr.${body}.sig`;
}

describe("useAuth / AuthProvider", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    getToken.mockReturnValue(null);
  });

  it("carrega usuario a partir do token no boot", async () => {
    getToken.mockReturnValue(makeJwt({ userId: "u1", email: "a@b.com", displayName: "Ada" }));
    const { AuthProvider, useAuth } = await import("@/features/auth/hooks/useAuth");
    const wrapper = ({ children }: { children: ReactNode }) => <AuthProvider>{children}</AuthProvider>;
    const { result } = renderHook(() => useAuth(), { wrapper });
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.user).toEqual({ id: "u1", email: "a@b.com", displayName: "Ada" });
  });

  it("token invalido deixa user null", async () => {
    getToken.mockReturnValue("not-a-jwt");
    const { AuthProvider, useAuth } = await import("@/features/auth/hooks/useAuth");
    const wrapper = ({ children }: { children: ReactNode }) => <AuthProvider>{children}</AuthProvider>;
    const { result } = renderHook(() => useAuth(), { wrapper });
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.user).toBeNull();
  });

  it("token sem userId deixa user null", async () => {
    getToken.mockReturnValue(makeJwt({ email: "x@y.com" }));
    const { AuthProvider, useAuth } = await import("@/features/auth/hooks/useAuth");
    const wrapper = ({ children }: { children: ReactNode }) => <AuthProvider>{children}</AuthProvider>;
    const { result } = renderHook(() => useAuth(), { wrapper });
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.user).toBeNull();
  });

  it("signUp salva token e usuario; erro devolve message", async () => {
    register
      .mockResolvedValueOnce({ token: "t1", user: { id: "1", email: "n@e.com", displayName: null } })
      .mockRejectedValueOnce(new Error("email em uso"));
    const { AuthProvider, useAuth } = await import("@/features/auth/hooks/useAuth");
    const wrapper = ({ children }: { children: ReactNode }) => <AuthProvider>{children}</AuthProvider>;
    const { result } = renderHook(() => useAuth(), { wrapper });
    await waitFor(() => expect(result.current.loading).toBe(false));

    let ok: { error?: string } = { error: "x" };
    await act(async () => {
      ok = await result.current.signUp("n@e.com", "pw", "Nome");
    });
    expect(ok).toEqual({});
    expect(setToken).toHaveBeenCalledWith("t1");
    expect(result.current.user?.id).toBe("1");

    let fail: { error?: string } = {};
    await act(async () => {
      fail = await result.current.signUp("n@e.com", "pw");
    });
    expect(fail.error).toBe("email em uso");
  });

  it("signIn e signOut", async () => {
    login.mockResolvedValue({ token: "t2", user: { id: "2", email: "b@c.com", displayName: "B" } });
    const { AuthProvider, useAuth } = await import("@/features/auth/hooks/useAuth");
    const wrapper = ({ children }: { children: ReactNode }) => <AuthProvider>{children}</AuthProvider>;
    const { result } = renderHook(() => useAuth(), { wrapper });
    await waitFor(() => expect(result.current.loading).toBe(false));

    await act(async () => {
      await result.current.signIn("b@c.com", "pw");
    });
    expect(result.current.user?.id).toBe("2");

    act(() => result.current.signOut());
    expect(removeToken).toHaveBeenCalled();
    expect(result.current.user).toBeNull();
  });

  it("useAuth fora do provider lanca", async () => {
    const { useAuth } = await import("@/features/auth/hooks/useAuth");
    expect(() => renderHook(() => useAuth())).toThrow(/AuthProvider/);
  });
});
