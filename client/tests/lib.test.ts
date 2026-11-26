import { describe, it, expect, vi } from "vitest";
import { cn } from "@/shared/lib/utils";
import { generateUUID } from "@/shared/lib/uuid";

describe("cn", () => {
  it("mergeia classes e resolve conflitos do tailwind", () => {
    expect(cn("px-2", "px-4")).toBe("px-4");
    expect(cn("text-sm", false && "hidden", "font-bold")).toBe("text-sm font-bold");
  });
});

describe("generateUUID", () => {
  it("usa crypto.randomUUID quando disponivel", () => {
    const spy = vi.spyOn(crypto, "randomUUID").mockReturnValue("11111111-2222-4333-8444-555555555555");
    expect(generateUUID()).toBe("11111111-2222-4333-8444-555555555555");
    spy.mockRestore();
  });

  it("cai no fallback quando randomUUID nao existe", () => {
    const original = crypto.randomUUID;
    // @ts-expect-error forcando ausencia do metodo
    crypto.randomUUID = undefined;
    const id = generateUUID();
    expect(id).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
    crypto.randomUUID = original;
  });
});
