import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { API } from "@/shared/services/api";
import { useAuth } from "@/features/auth/hooks/useAuth";
import { toast } from "sonner";

export type AltInvestment = {
  id: string;
  name: string;
  type?: string;
  investedAmount: number;
  currentValue: number;
  purchaseDate?: string;
  maturityDate?: string;
  expectedReturn?: number;
  riskLevel?: string;
  platform?: string;
  notes?: string;
  logoUrl?: string;
  isActive: boolean;
  currency?: string;
};

export type AltEarning = {
  id: string;
  investmentId: string;
  amount: number;
  type: string;
  date: string;
  notes?: string;
};

export function useAltInvestments() {
  const { user } = useAuth();
  const qc = useQueryClient();

  const invalidate = () => {
    qc.invalidateQueries({ queryKey: ["alt-investments"] });
    qc.invalidateQueries({ queryKey: ["alt-investment-earnings"] });
  };

  const query = useQuery({
    queryKey: ["alt-investments", user?.id],
    queryFn: () => API.get("/alt-investments").then((r) => r.data as AltInvestment[]),
    enabled: !!user,
  });

  const investments = query.data ?? [];

  const earningsQuery = useQuery({
    queryKey: ["alt-investment-earnings", user?.id, investments.map((i) => i.id).join(",")],
    queryFn: async () => {
      // allSettled: falha de um investimento nao zera o historico dos demais
      const results = await Promise.allSettled(
        investments.map((inv) =>
          API.get(`/alt-investments/${inv.id}/earnings`).then((r) => r.data as AltEarning[])
        )
      );
      const failed = results.filter((r) => r.status === "rejected").length;
      if (failed > 0) {
        toast.error(
          failed === investments.length
            ? "Não foi possível carregar os ganhos"
            : `Falha ao carregar ganhos de ${failed} investimento(s)`
        );
      }
      return results.flatMap((r) => (r.status === "fulfilled" ? r.value : []));
    },
    enabled: !!user && investments.length > 0,
  });

  const addInvestment = useMutation({
    mutationFn: (a: Partial<AltInvestment>) => API.post("/alt-investments", a),
    onSuccess: () => { invalidate(); toast.success("Investimento criado!"); },
    onError: (e: Error) => toast.error(e.message),
  });

  const updateInvestment = useMutation({
    mutationFn: ({ id, ...d }: Partial<AltInvestment> & { id: string }) =>
      API.put(`/alt-investments/${id}`, d),
    onSuccess: () => { invalidate(); toast.success("Atualizado!"); },
    onError: (e: Error) => toast.error(e.message),
  });

  const deleteInvestment = useMutation({
    mutationFn: (id: string) => API.del(`/alt-investments/${id}`),
    onSuccess: () => { invalidate(); toast.success("Removido!"); },
    onError: (e: Error) => toast.error(e.message),
  });

  const addEarning = useMutation({
    mutationFn: ({ investmentId, ...e }: { investmentId: string; amount: number; date: string; notes?: string | null; type?: string }) =>
      API.post(`/alt-investments/${investmentId}/earnings`, {
        type: e.type || "appreciation",
        amount: e.amount,
        date: e.date,
        notes: e.notes ?? null,
      }),
    onSuccess: () => { invalidate(); toast.success("Ganho registrado!"); },
    onError: (e: Error) => toast.error(e.message),
  });

  const updateEarning = useMutation({
    mutationFn: ({ id, amount, date, notes, type }: { id: string; amount: number; date: string; notes?: string | null; type?: string }) =>
      API.put(`/alt-investments/earnings/${id}`, {
        amount,
        date,
        notes: notes ?? null,
        ...(type ? { type } : {}),
      }),
    onSuccess: () => { invalidate(); toast.success("Ganho atualizado!"); },
    onError: (e: Error) => toast.error(e.message),
  });

  const deleteEarning = useMutation({
    mutationFn: (id: string) => API.del(`/alt-investments/earnings/${id}`),
    onSuccess: () => { invalidate(); toast.success("Ganho removido!"); },
    onError: (e: Error) => toast.error(e.message),
  });

  const uploadLogo = async (file: File): Promise<string> => {
    const { url } = await API.upload(file, "investment-logos");
    return url;
  };

  return {
    ...query,
    investments,
    earnings: earningsQuery.data ?? [],
    addInvestment,
    updateInvestment,
    deleteInvestment,
    addEarning,
    updateEarning,
    deleteEarning,
    uploadLogo,
  };
}
