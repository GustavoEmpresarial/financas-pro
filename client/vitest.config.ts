import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react-swc";
import path from "path";

export default defineConfig({
  plugins: [react()],
  test: {
    environment: "jsdom",
    globals: true,
    // tests/ alem de src/: os testes que atravessam camadas vivem fora da
    // arvore de codigo, e os de unidade continuam podendo ficar ao lado do
    // arquivo que testam.
    include: ["src/**/*.{test,spec}.{ts,tsx}", "tests/**/*.{test,spec}.{ts,tsx}"],
    coverage: {
      provider: "v8",
      reporter: ["text", "json-summary"],
      include: [
        "src/shared/lib/**",
        "src/shared/services/**",
        "src/shared/hooks/**",
        "src/shared/components/CurrencyInput.tsx",
        "src/features/**/hooks/**",
      ],
      exclude: [
        "android/**",
        "dist/**",
        "node_modules/**",
        "**/*.d.ts",
        "**/main.tsx",
        "src/app/**",
        // shadcn toast state machine + next-themes provider wiring — not domain logic
        "src/shared/hooks/use-toast.ts",
        "src/shared/hooks/useTheme.tsx",
      ],
      thresholds: {
        statements: 80,
      },
    },
  },
  resolve: {
    alias: { "@": path.resolve(__dirname, "./src") },
  },
});
