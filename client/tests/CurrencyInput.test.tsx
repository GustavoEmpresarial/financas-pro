import { describe, it, expect, vi } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";
import { CurrencyInput } from "@/shared/components/CurrencyInput";

describe("CurrencyInput", () => {
  it("modo nao-controlado formata digitos e preenche hidden input", () => {
    render(<CurrencyInput name="amount" defaultValue={12.5} />);
    const visible = screen.getByPlaceholderText("0,00") as HTMLInputElement;
    expect(visible.value).toMatch(/12,50/);

    const hidden = document.querySelector('input[type="hidden"][name="amount"]') as HTMLInputElement;
    expect(hidden).toBeTruthy();
    expect(Number(hidden.value)).toBe(12.5);

    fireEvent.change(visible, { target: { value: "199" } });
    expect(Number(hidden.value)).toBe(1.99);
  });

  it("modo controlado chama onValueChange com string numerica", () => {
    const onValueChange = vi.fn();
    render(<CurrencyInput value="10.00" onValueChange={onValueChange} />);
    const visible = screen.getByPlaceholderText("0,00");
    fireEvent.change(visible, { target: { value: "2500" } });
    expect(onValueChange).toHaveBeenCalledWith("25");
    expect(document.querySelector('input[type="hidden"]')).toBeNull();
  });

  it("allowNegative aceita sinal de menos", () => {
    const onValueChange = vi.fn();
    render(<CurrencyInput value="0" onValueChange={onValueChange} allowNegative />);
    fireEvent.change(screen.getByPlaceholderText("0,00"), { target: { value: "-150" } });
    expect(onValueChange).toHaveBeenCalledWith("-1.5");
  });

  it("sem digitos mostra placeholder e valor 0 no hidden", () => {
    render(<CurrencyInput name="x" defaultValue={0} />);
    expect((screen.getByPlaceholderText("0,00") as HTMLInputElement).value).toBe("");
    const hidden = document.querySelector('input[type="hidden"]') as HTMLInputElement;
    expect(Number(hidden.value)).toBe(0);
  });
});
