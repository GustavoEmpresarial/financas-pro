import { useState, useMemo, useEffect, useRef } from "react";
import { resolveAssetUrl } from "@/shared/services/api";
import { format, differenceInDays, addDays } from "date-fns";
import {
  Plus, Trash2, ImagePlus, Gamepad2, DollarSign, CalendarClock,
  TrendingUp, Clock, Pencil, AlertTriangle, X, Check,
} from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/shared/components/ui/card";
import { Button } from "@/shared/components/ui/button";
import { Input } from "@/shared/components/ui/input";
import { CurrencyInput } from "@/shared/components/CurrencyInput";
import { Label } from "@/shared/components/ui/label";
import { Textarea } from "@/shared/components/ui/textarea";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/shared/components/ui/select";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@/shared/components/ui/dialog";
import {
  AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent,
  AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle,
} from "@/shared/components/ui/alert-dialog";
import { Badge } from "@/shared/components/ui/badge";
import { Progress } from "@/shared/components/ui/progress";
import { useAltInvestments, AltInvestment, AltEarning } from "@/features/alt-investments/hooks/useAltInvestments";
import { toast } from "sonner";

const CURRENCIES: Record<string, { label: string; symbol: string; short: string }> = {
  BRL: { label: "Real (R$)", symbol: "R$", short: "real" },
  USD: { label: "Dólar ($)", symbol: "$", short: "dólar" },
  CRYPTO: { label: "Crypto / Token", symbol: "⟠", short: "crypto" },
};

/** Aceita "1,5" / "1.5" / "10" — evita parseFloat("1,5") === 1. */
function parseAmount(raw: string | null | undefined): number {
  if (raw == null || raw === "") return NaN;
  const n = parseFloat(String(raw).trim().replace(/\s/g, "").replace(",", "."));
  return Number.isFinite(n) ? n : NaN;
}

/** Valor com símbolo da moeda. CRYPTO nao usa mascara de centavos (digitar 1 = 1 token). */
function AmountField({
  currencyCode,
  name,
  value,
  onValueChange,
  required,
  className,
}: {
  currencyCode: string;
  name?: string;
  value?: string;
  onValueChange?: (v: string) => void;
  required?: boolean;
  className?: string;
}) {
  const cur = CURRENCIES[currencyCode] || CURRENCIES.BRL;
  const isCrypto = currencyCode === "CRYPTO";
  const [cryptoText, setCryptoText] = useState(value ?? "");

  useEffect(() => {
    if (isCrypto && value !== undefined) setCryptoText(value);
  }, [isCrypto, value]);

  if (isCrypto) {
    const controlled = value !== undefined;
    const display = controlled ? (value ?? "") : cryptoText;
    const numeric = parseAmount(display);
    return (
      <div className="relative">
        <span className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-sm font-medium text-muted-foreground">
          {cur.symbol}
        </span>
        <Input
          type="text"
          inputMode="decimal"
          autoComplete="off"
          required={required}
          placeholder="0"
          className={`pl-9 ${className || ""}`}
          value={display}
          onChange={(e) => {
            const next = e.target.value.replace(/[^\d.,]/g, "");
            if (controlled) onValueChange?.(next);
            else setCryptoText(next);
          }}
        />
        {!controlled && name && (
          <input type="hidden" name={name} value={Number.isFinite(numeric) ? numeric : ""} />
        )}
      </div>
    );
  }

  return (
    <div className="relative">
      <span className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-sm font-medium text-muted-foreground">
        {cur.symbol}
      </span>
      <CurrencyInput
        name={name}
        value={value}
        onValueChange={onValueChange}
        required={required}
        placeholder="0,00"
        className={`pl-9 ${className || ""}`}
      />
    </div>
  );
}

/**
 * Formats a date string (YYYY-MM-DD) for display without timezone conversion.
 * Uses parseISO + manual formatting to avoid UTC offset issues.
 */
function formatDateSafe(dateStr: string): string {
  const [year, month, day] = dateStr.split("-").map(Number);
  return `${String(day).padStart(2, "0")}/${String(month).padStart(2, "0")}/${year}`;
}

function DateWarning({ dateStr }: { dateStr: string }) {
  const [year, month, day] = dateStr.split("-").map(Number);
  const today = new Date();
  const inputDate = new Date(year, month - 1, day);

  const isFuture = inputDate > today;
  const diffDays = differenceInDays(today, inputDate);
  const isTooOld = diffDays > 365;

  if (!isFuture && !isTooOld) return null;

  return (
    <div className="flex items-center gap-1.5 text-xs text-amber-600 dark:text-amber-400 mt-1">
      <AlertTriangle className="h-3 w-3 shrink-0" />
      <span>
        {isFuture ? "Data no futuro — verifique se está correta." : "Data com mais de 1 ano — verifique se está correta."}
      </span>
    </div>
  );
}

function EditEarningRow({
  earning,
  currencyCode,
  onSave,
  onCancel,
}: {
  earning: AltEarning;
  currencyCode: string;
  onSave: (id: string, amount: number, date: string, notes: string | null) => Promise<void> | void;
  onCancel: () => void;
}) {
  const [amount, setAmount] = useState(String(earning.amount));
  const [date, setDate] = useState(earning.date);
  const [notes, setNotes] = useState(earning.notes || "");
  const [saving, setSaving] = useState(false);

  const handleSave = async () => {
    const parsed = parseAmount(amount);
    if (!Number.isFinite(parsed) || parsed <= 0) {
      toast.error("Informe um valor maior que zero");
      return;
    }
    if (!date) {
      toast.error("Informe a data");
      return;
    }
    setSaving(true);
    try {
      await onSave(earning.id, parsed, date, notes || null);
    } catch {
      // toast via mutation onError
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="flex flex-col gap-2 px-3 py-2 bg-muted/50">
      <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
        <AmountField currencyCode={currencyCode} value={amount} onValueChange={setAmount} className="h-7 text-xs" />
        <Input type="date" value={date} onChange={(e) => setDate(e.target.value)} className="h-7 text-xs" />
        <Input value={notes} onChange={(e) => setNotes(e.target.value)} placeholder="Notas" className="h-7 text-xs" />
      </div>
      {date && <DateWarning dateStr={date} />}
      <div className="flex gap-1 justify-end">
        <Button variant="ghost" size="icon" className="h-6 w-6" onClick={onCancel} disabled={saving}>
          <X className="h-3 w-3" />
        </Button>
        <Button variant="ghost" size="icon" className="h-6 w-6 text-primary" onClick={handleSave} disabled={saving}>
          <Check className="h-3 w-3" />
        </Button>
      </div>
    </div>
  );
}

function EditInvestmentDialog({
  inv,
  onSave,
  onUploadLogo,
}: {
  inv: AltInvestment;
  onSave: (updates: Partial<AltInvestment> & { id: string }) => Promise<unknown>;
  onUploadLogo: (file: File) => Promise<string>;
}) {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState(inv.name);
  const [description, setDescription] = useState(inv.notes || "");
  const currency = inv.currency || "BRL";
  const [investedAmount, setInvestedAmount] = useState(String(inv.investedAmount));
  const [expirationDate, setExpirationDate] = useState(inv.maturityDate || "");
  const [logoFile, setLogoFile] = useState<File | null>(null);
  const [logoPreview, setLogoPreview] = useState<string | null>(inv.logoUrl || null);
  const [saving, setSaving] = useState(false);

  // Dialog fica montado no card — seed so na subida de `open` (refetch nao apaga edicao em curso).
  const wasOpen = useRef(false);
  useEffect(() => {
    if (open && !wasOpen.current) {
      setName(inv.name);
      setDescription(inv.notes || "");
      setInvestedAmount(String(inv.investedAmount));
      setExpirationDate(inv.maturityDate || "");
      setLogoFile(null);
      setLogoPreview(inv.logoUrl || null);
    }
    wasOpen.current = open;
  }, [open, inv]);

  const handleLogoChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      setLogoFile(file);
      setLogoPreview(URL.createObjectURL(file));
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const amount = parseAmount(investedAmount);
    if (!name.trim()) {
      toast.error("Informe o nome");
      return;
    }
    if (!Number.isFinite(amount) || amount < 0) {
      toast.error("Informe um valor investido válido");
      return;
    }
    setSaving(true);
    try {
      let logoUrl = inv.logoUrl;
      if (logoFile) {
        try {
          logoUrl = await onUploadLogo(logoFile);
        } catch {
          toast.error("Falha ao enviar a logo");
          return;
        }
      }
      // Moeda nao vai no patch — trocar BRL↔USD sem conversao corrompe totais/ganhos.
      await onSave({
        id: inv.id,
        name: name.trim(),
        notes: description.trim() || null,
        investedAmount: amount,
        maturityDate: expirationDate || null,
        logoUrl,
      } as Partial<AltInvestment> & { id: string });
      setOpen(false);
    } catch {
      // erro de API ja toasta via onError da mutation
    } finally {
      setSaving(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button size="sm" variant="ghost" className="text-muted-foreground hover:text-primary">
          <Pencil className="h-3.5 w-3.5" />
        </Button>
      </DialogTrigger>
      <DialogContent className="max-w-md">
        <DialogHeader><DialogTitle>Editar Investimento</DialogTitle></DialogHeader>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="flex items-center gap-4">
            <label className="flex h-16 w-16 cursor-pointer items-center justify-center rounded-xl border-2 border-dashed border-border hover:border-primary transition-colors overflow-hidden">
              {logoPreview ? (
                <img
                  src={logoPreview.startsWith("blob:") ? logoPreview : resolveAssetUrl(logoPreview)}
                  alt="Logo"
                  className="h-full w-full object-cover"
                />
              ) : (
                <ImagePlus className="h-6 w-6 text-muted-foreground" />
              )}
              <input type="file" accept="image/*" className="hidden" onChange={handleLogoChange} />
            </label>
            <div className="flex-1 space-y-2">
              <Label>Nome *</Label>
              <Input value={name} onChange={(e) => setName(e.target.value)} required maxLength={200} />
            </div>
          </div>
          <div className="space-y-2">
            <Label>Descrição</Label>
            <Textarea value={description} onChange={(e) => setDescription(e.target.value)} rows={2} maxLength={1000} />
          </div>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label>Moeda</Label>
              <Input value={CURRENCIES[currency]?.label || currency} disabled readOnly />
              <p className="text-xs text-muted-foreground">Definida na criação — não pode ser alterada.</p>
            </div>
            <div className="space-y-2">
              <Label>Valor Investido ({CURRENCIES[currency]?.symbol || "R$"}) *</Label>
              <AmountField currencyCode={currency} value={investedAmount} onValueChange={setInvestedAmount} required />
            </div>
          </div>
          <div className="space-y-2">
            <Label>Data de Expiração</Label>
            <Input type="date" value={expirationDate} onChange={(e) => setExpirationDate(e.target.value)} />
          </div>
          <Button type="submit" className="w-full" disabled={saving}>
            {saving ? "Salvando..." : "Salvar Alterações"}
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}

function InvestmentCard({
  inv,
  invEarnings,
  onAddEarning,
  onUpdateEarning,
  onDeleteEarning,
  onUpdateInvestment,
  onDelete,
  onUploadLogo,
}: {
  inv: AltInvestment;
  invEarnings: AltEarning[];
  onAddEarning: (investmentId: string, amount: number, date: string, notes: string) => Promise<unknown>;
  onUpdateEarning: (id: string, amount: number, date: string, notes: string | null) => Promise<unknown>;
  onDeleteEarning: (id: string) => void;
  onUpdateInvestment: (updates: Partial<AltInvestment> & { id: string }) => Promise<unknown>;
  onDelete: (id: string) => void;
  onUploadLogo: (file: File) => Promise<string>;
}) {
  const [earningOpen, setEarningOpen] = useState(false);
  const [showEarnings, setShowEarnings] = useState(false);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [deleteEarningId, setDeleteEarningId] = useState<string | null>(null);
  const [editingEarningId, setEditingEarningId] = useState<string | null>(null);
  const [earningDate, setEarningDate] = useState(format(new Date(), "yyyy-MM-dd"));
  const [earningSaving, setEarningSaving] = useState(false);
  const currencyCode = inv.currency || "BRL";
  const cur = CURRENCIES[currencyCode] || CURRENCIES.BRL;

  const totalEarned = invEarnings.reduce((s, e) => s + e.amount, 0);
  const paybackPct = inv.investedAmount > 0 ? Math.min((totalEarned / inv.investedAmount) * 100, 100) : 0;
  const remaining = Math.max(inv.investedAmount - totalEarned, 0);

  const uniqueDays = new Set(invEarnings.map((e) => e.date)).size;
  const avgDaily = uniqueDays > 0 ? totalEarned / uniqueDays : 0;
  const daysToPayback = avgDaily > 0 && remaining > 0 ? Math.ceil(remaining / avgDaily) : null;
  const paybackDate = daysToPayback ? addDays(new Date(), daysToPayback) : null;

  const hasExpiration = !!inv.maturityDate;
  const daysUntilExpiry = hasExpiration ? differenceInDays(new Date(inv.maturityDate! + "T12:00:00"), new Date()) : null;
  const projectedEarningsAtExpiry = hasExpiration && avgDaily > 0 && daysUntilExpiry !== null && daysUntilExpiry > 0
    ? totalEarned + avgDaily * daysUntilExpiry
    : null;
  const projectedProfit = projectedEarningsAtExpiry !== null ? projectedEarningsAtExpiry - inv.investedAmount : null;

  const formatVal = (v: number) => `${cur.symbol} ${v.toLocaleString("pt-BR", { minimumFractionDigits: 2 })}`;

  const handleEarningSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const fd = new FormData(e.currentTarget);
    const amount = parseAmount(fd.get("amount") as string);
    const dateValue = fd.get("date") as string;
    if (!Number.isFinite(amount) || amount <= 0) {
      toast.error("Informe um valor maior que zero");
      return;
    }
    if (!dateValue) {
      toast.error("Informe a data");
      return;
    }
    setEarningSaving(true);
    try {
      await onAddEarning(inv.id, amount, dateValue, (fd.get("notes") as string) || "");
      setEarningOpen(false);
      setEarningDate(format(new Date(), "yyyy-MM-dd"));
    } catch {
      // toast via mutation onError
    } finally {
      setEarningSaving(false);
    }
  };

  return (
    <>
      <Card className="glass-card overflow-hidden">
        <CardHeader className="pb-3">
          <div className="flex items-start justify-between">
            <div className="flex items-center gap-3">
              {inv.logoUrl ? (
                <img src={resolveAssetUrl(inv.logoUrl)} alt={inv.name} className="h-10 w-10 rounded-lg object-cover" />
              ) : (
                <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10">
                  <Gamepad2 className="h-5 w-5 text-primary" />
                </div>
              )}
              <div>
                <CardTitle className="text-base">{inv.name}</CardTitle>
                {inv.notes && <p className="text-xs text-muted-foreground mt-0.5">{inv.notes}</p>}
              </div>
            </div>
            <div className="flex items-center gap-1">
              <Badge variant="outline" className="text-xs">{cur.label}</Badge>
              {hasExpiration && daysUntilExpiry !== null && (
                <Badge variant={daysUntilExpiry <= 7 ? "destructive" : "secondary"} className="text-xs">
                  {daysUntilExpiry > 0 ? `${daysUntilExpiry}d restantes` : "Expirado"}
                </Badge>
              )}
            </div>
          </div>
        </CardHeader>

        <CardContent className="space-y-4">
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <div>
              <p className="text-[10px] uppercase tracking-wider text-muted-foreground">Investido</p>
              <p className="text-sm font-bold">{formatVal(inv.investedAmount)}</p>
            </div>
            <div>
              <p className="text-[10px] uppercase tracking-wider text-muted-foreground">Ganho Total</p>
              <p className="text-sm font-bold text-income">{formatVal(totalEarned)}</p>
            </div>
            <div>
              <p className="text-[10px] uppercase tracking-wider text-muted-foreground">Média/Dia</p>
              <p className="text-sm font-bold">{avgDaily > 0 ? formatVal(avgDaily) : "—"}</p>
            </div>
            <div>
              <p className="text-[10px] uppercase tracking-wider text-muted-foreground">Faltam</p>
              <p className="text-sm font-bold">{remaining > 0 ? formatVal(remaining) : "✅ Pago!"}</p>
            </div>
          </div>

          <div>
            <div className="flex items-center justify-between mb-1">
              <span className="text-xs text-muted-foreground">Payback</span>
              <span className="text-xs font-medium">{paybackPct.toFixed(1)}%</span>
            </div>
            <Progress value={paybackPct} className="h-2" />
          </div>

          {daysToPayback && paybackDate && (
            <div className="flex items-center gap-2 rounded-lg bg-muted/50 px-3 py-2">
              <Clock className="h-4 w-4 text-primary" />
              <p className="text-xs">
                Retorno estimado em <strong>{daysToPayback} dias</strong>{" "}
                ({daysToPayback > 30 ? `~${Math.round(daysToPayback / 30)} meses` : `${daysToPayback}d`})
                — por volta de <strong>{format(paybackDate, "dd/MM/yyyy")}</strong>
              </p>
            </div>
          )}

          {hasExpiration && projectedProfit !== null && (
            <div className={`flex items-center gap-2 rounded-lg px-3 py-2 ${projectedProfit >= 0 ? "bg-income/10" : "bg-expense/10"}`}>
              <TrendingUp className="h-4 w-4" />
              <p className="text-xs">
                Projeção até expirar ({daysUntilExpiry}d):{" "}
                <strong className={projectedProfit >= 0 ? "text-income" : "text-expense"}>
                  {projectedProfit >= 0 ? "+" : ""}{formatVal(projectedProfit)} lucro
                </strong>
                {" "}(Total: {formatVal(projectedEarningsAtExpiry!)})
              </p>
            </div>
          )}

          <div className="flex items-center gap-2">
            <Dialog open={earningOpen} onOpenChange={setEarningOpen}>
              <DialogTrigger asChild>
                <Button size="sm" variant="outline" className="flex-1">
                  <DollarSign className="mr-1 h-3 w-3" /> Registrar Ganho
                </Button>
              </DialogTrigger>
              <DialogContent>
                <DialogHeader><DialogTitle>Registrar Ganho — {inv.name}</DialogTitle></DialogHeader>
                <form onSubmit={handleEarningSubmit} className="space-y-4">
                  <div className="space-y-2">
                    <Label>Valor em {cur.short} ({cur.symbol})</Label>
                    <AmountField currencyCode={currencyCode} name="amount" required />
                    <p className="text-xs text-muted-foreground">
                      Mesma moeda do investimento — não converte para real.
                    </p>
                  </div>
                  <div className="space-y-2">
                    <Label>Data</Label>
                    <Input
                      name="date"
                      type="date"
                      required
                      value={earningDate}
                      onChange={(e) => setEarningDate(e.target.value)}
                    />
                    {earningDate && <DateWarning dateStr={earningDate} />}
                  </div>
                  <div className="space-y-2">
                    <Label>Observação (opcional)</Label>
                    <Input name="notes" placeholder="Ex: bônus diário" maxLength={500} />
                  </div>
                  <Button type="submit" className="w-full" disabled={earningSaving}>
                    {earningSaving ? "Salvando..." : "Salvar Ganho"}
                  </Button>
                </form>
              </DialogContent>
            </Dialog>

            <Button size="sm" variant="ghost" onClick={() => setShowEarnings(!showEarnings)}>
              <CalendarClock className="mr-1 h-3 w-3" /> {showEarnings ? "Ocultar" : "Histórico"}
            </Button>

            <EditInvestmentDialog inv={inv} onSave={onUpdateInvestment} onUploadLogo={onUploadLogo} />

            <Button
              size="sm"
              variant="ghost"
              className="text-muted-foreground hover:text-expense"
              onClick={() => setDeleteDialogOpen(true)}
            >
              <Trash2 className="h-3.5 w-3.5" />
            </Button>
          </div>

          {showEarnings && (
            <div className="max-h-64 overflow-y-auto divide-y rounded-lg border">
              {invEarnings.length === 0 ? (
                <p className="py-4 text-center text-xs text-muted-foreground">Nenhum ganho registrado</p>
              ) : (
                invEarnings.map((e) =>
                  editingEarningId === e.id ? (
                    <EditEarningRow
                      key={e.id}
                      earning={e}
                      currencyCode={currencyCode}
                      onSave={async (id, amount, date, notes) => {
                        await onUpdateEarning(id, amount, date, notes);
                        setEditingEarningId(null);
                      }}
                      onCancel={() => setEditingEarningId(null)}
                    />
                  ) : (
                    <div key={e.id} className="flex items-center justify-between px-3 py-2 text-xs hover:bg-muted/30">
                      <div>
                        <span className="font-medium">{formatDateSafe(e.date)}</span>
                        {e.notes && <span className="ml-2 text-muted-foreground">— {e.notes}</span>}
                      </div>
                      <div className="flex items-center gap-1">
                        <span className="font-semibold text-income">{formatVal(e.amount)}</span>
                        <Button variant="ghost" size="icon" className="h-5 w-5" onClick={() => setEditingEarningId(e.id)}>
                          <Pencil className="h-3 w-3" />
                        </Button>
                        <Button variant="ghost" size="icon" className="h-5 w-5" onClick={() => setDeleteEarningId(e.id)}>
                          <Trash2 className="h-3 w-3" />
                        </Button>
                      </div>
                    </div>
                  )
                )
              )}
            </div>
          )}
        </CardContent>
      </Card>

      <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Excluir investimento?</AlertDialogTitle>
            <AlertDialogDescription>
              Isso removerá permanentemente <strong>{inv.name}</strong> e todos os ganhos associados. Esta ação não pode ser desfeita.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction className="bg-destructive text-destructive-foreground hover:bg-destructive/90" onClick={() => onDelete(inv.id)}>
              Excluir
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog open={!!deleteEarningId} onOpenChange={(open) => !open && setDeleteEarningId(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Excluir ganho?</AlertDialogTitle>
            <AlertDialogDescription>
              Tem certeza de que deseja remover este registro de ganho? Esta ação não pode ser desfeita.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={() => { if (deleteEarningId) { onDeleteEarning(deleteEarningId); setDeleteEarningId(null); } }}
            >
              Excluir
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}

function formatByCurrency(v: number, currencyCode: string) {
  const cur = CURRENCIES[currencyCode] || CURRENCIES.BRL;
  return `${cur.symbol} ${v.toLocaleString("pt-BR", { minimumFractionDigits: 2 })}`;
}

export default function AltInvestments() {
  const { investments, earnings, addInvestment, updateInvestment, deleteInvestment, addEarning, updateEarning, deleteEarning, uploadLogo } = useAltInvestments();
  const [open, setOpen] = useState(false);
  const [logoFile, setLogoFile] = useState<File | null>(null);
  const [logoPreview, setLogoPreview] = useState<string | null>(null);
  const [currency, setCurrency] = useState("BRL");
  const [creating, setCreating] = useState(false);

  const earningsByInv = useMemo(() => {
    const map: Record<string, AltEarning[]> = {};
    earnings.forEach((e) => {
      if (!map[e.investmentId]) map[e.investmentId] = [];
      map[e.investmentId].push(e);
    });
    return map;
  }, [earnings]);

  // Totais por moeda — nao somar USD com BRL no mesmo card.
  const totalsByCurrency = useMemo(() => {
    const map: Record<string, { invested: number; earned: number }> = {};
    investments.forEach((i) => {
      const code = i.currency || "BRL";
      if (!map[code]) map[code] = { invested: 0, earned: 0 };
      map[code].invested += i.investedAmount;
      map[code].earned += (earningsByInv[i.id] || []).reduce((s, e) => s + e.amount, 0);
    });
    return map;
  }, [investments, earningsByInv]);

  const summaryCurrencies = Object.keys(totalsByCurrency);

  const handleLogoChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      setLogoFile(file);
      setLogoPreview(URL.createObjectURL(file));
    }
  };

  const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const fd = new FormData(e.currentTarget);
    const amount = parseAmount(fd.get("invested_amount") as string);
    if (!Number.isFinite(amount) || amount < 0) {
      toast.error("Informe um valor investido válido");
      return;
    }
    setCreating(true);
    try {
      let logoUrl: string | null = null;
      if (logoFile) {
        try {
          logoUrl = await uploadLogo(logoFile);
        } catch {
          toast.error("Falha ao enviar a logo");
          return;
        }
      }
      await addInvestment.mutateAsync({
        name: fd.get("name") as string,
        notes: (fd.get("description") as string) || null,
        logoUrl,
        currency,
        investedAmount: amount,
        maturityDate: (fd.get("expiration_date") as string) || null,
      } as Partial<AltInvestment>);
      setOpen(false);
      setLogoFile(null);
      setLogoPreview(null);
      setCurrency("BRL");
    } catch {
      // erro de API ja toasta via onError da mutation
    } finally {
      setCreating(false);
    }
  };

  return (
    <div className="space-y-6 animate-fade-in">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Investimentos Alternativos</h1>
          <p className="text-sm text-muted-foreground">Web3, jogos, plataformas — controle ganhos diários e payback</p>
        </div>
        <Dialog open={open} onOpenChange={setOpen}>
          <DialogTrigger asChild>
            <Button size="sm"><Plus className="mr-2 h-4 w-4" />Novo Investimento</Button>
          </DialogTrigger>
          <DialogContent className="max-w-md">
            <DialogHeader><DialogTitle>Novo Investimento Alternativo</DialogTitle></DialogHeader>
            <form onSubmit={handleSubmit} className="space-y-4">
              <div className="flex items-center gap-4">
                <label className="flex h-16 w-16 cursor-pointer items-center justify-center rounded-xl border-2 border-dashed border-border hover:border-primary transition-colors overflow-hidden">
                  {logoPreview ? (
                    <img src={logoPreview} alt="Logo" className="h-full w-full object-cover" />
                  ) : (
                    <ImagePlus className="h-6 w-6 text-muted-foreground" />
                  )}
                  <input type="file" accept="image/*" className="hidden" onChange={handleLogoChange} />
                </label>
                <div className="flex-1 space-y-2">
                  <Label>Nome *</Label>
                  <Input name="name" required placeholder="Ex: Pixels, Axie, BoomLand" maxLength={200} />
                </div>
              </div>
              <div className="space-y-2">
                <Label>Descrição</Label>
                <Textarea name="description" placeholder="Detalhes do investimento..." rows={2} maxLength={1000} />
              </div>
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div className="space-y-2">
                  <Label>Moeda *</Label>
                  <Select value={currency} onValueChange={setCurrency} required>
                    <SelectTrigger><SelectValue /></SelectTrigger>
                    <SelectContent>
                      {Object.entries(CURRENCIES).map(([k, v]) => (
                        <SelectItem key={k} value={k}>{v.label}</SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <div className="space-y-2">
                  <Label>Valor Investido ({CURRENCIES[currency]?.symbol || "R$"}) *</Label>
                  <AmountField currencyCode={currency} name="invested_amount" required />
                </div>
              </div>
              <div className="space-y-2">
                <Label>Data de Expiração (opcional)</Label>
                <Input name="expiration_date" type="date" />
              </div>
              <Button type="submit" className="w-full" disabled={creating || addInvestment.isPending}>
                {creating ? "Salvando..." : "Salvar"}
              </Button>
            </form>
          </DialogContent>
        </Dialog>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <Card className="glass-card">
          <CardHeader className="pb-2"><CardTitle className="text-sm font-medium text-muted-foreground">Total Investido</CardTitle></CardHeader>
          <CardContent className="space-y-1">
            {summaryCurrencies.length === 0 ? (
              <p className="text-2xl font-bold">{formatByCurrency(0, "BRL")}</p>
            ) : (
              summaryCurrencies.map((code) => (
                <p key={code} className={summaryCurrencies.length > 1 ? "text-lg font-bold" : "text-2xl font-bold"}>
                  {formatByCurrency(totalsByCurrency[code].invested, code)}
                </p>
              ))
            )}
          </CardContent>
        </Card>
        <Card className="glass-card">
          <CardHeader className="pb-2"><CardTitle className="text-sm font-medium text-muted-foreground">Total Ganho</CardTitle></CardHeader>
          <CardContent className="space-y-1">
            {summaryCurrencies.length === 0 ? (
              <p className="text-2xl font-bold text-income">{formatByCurrency(0, "BRL")}</p>
            ) : (
              summaryCurrencies.map((code) => (
                <p key={code} className={`text-income ${summaryCurrencies.length > 1 ? "text-lg font-bold" : "text-2xl font-bold"}`}>
                  {formatByCurrency(totalsByCurrency[code].earned, code)}
                </p>
              ))
            )}
          </CardContent>
        </Card>
        <Card className="glass-card">
          <CardHeader className="pb-2"><CardTitle className="text-sm font-medium text-muted-foreground">Lucro / Prejuízo</CardTitle></CardHeader>
          <CardContent className="space-y-1">
            {summaryCurrencies.length === 0 ? (
              <p className="text-2xl font-bold">{formatByCurrency(0, "BRL")}</p>
            ) : (
              summaryCurrencies.map((code) => {
                const profit = totalsByCurrency[code].earned - totalsByCurrency[code].invested;
                return (
                  <p key={code} className={`${profit >= 0 ? "text-income" : "text-expense"} ${summaryCurrencies.length > 1 ? "text-lg font-bold" : "text-2xl font-bold"}`}>
                    {profit >= 0 ? "+" : ""}{formatByCurrency(profit, code)}
                  </p>
                );
              })
            )}
          </CardContent>
        </Card>
      </div>

      {investments.length === 0 ? (
        <Card className="glass-card">
          <CardContent className="py-12 text-center text-sm text-muted-foreground">
            Nenhum investimento alternativo cadastrado
          </CardContent>
        </Card>
      ) : (
        <div className="grid gap-4 md:grid-cols-2">
          {investments.map((inv) => (
            <InvestmentCard
              key={inv.id}
              inv={inv}
              invEarnings={earningsByInv[inv.id] || []}
              onAddEarning={(investmentId, amount, date, notes) =>
                addEarning.mutateAsync({ investmentId, amount, date, notes: notes || null })
              }
              onUpdateEarning={(id, amount, date, notes) =>
                updateEarning.mutateAsync({ id, amount, date, notes })
              }
              onDeleteEarning={(id) => deleteEarning.mutate(id)}
              onUpdateInvestment={(updates) => updateInvestment.mutateAsync(updates)}
              onDelete={(id) => deleteInvestment.mutate(id)}
              onUploadLogo={uploadLogo}
            />
          ))}
        </div>
      )}
    </div>
  );
}
