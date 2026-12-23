import { useGetTemplateById, useListTemplates } from "@/shared/api/generated/api";
import type { TemplateKind } from "@/shared/api/generated/model";
import { Select } from "@/shared/ui/ui";

/** The template a product or banner uses: its own, else the workspace default of that kind. */
export function useTemplateFor(kind: TemplateKind, id?: string | null) {
  const list = useListTemplates();
  const tid = id || list.data?.find((t) => t.isDefault && t.kind === kind)?.id || "";
  const template = useGetTemplateById(tid, { query: { enabled: !!tid } });
  return { ...template, isPending: list.isPending || template.isPending, templates: list.data ?? [] };
}

/** Picks a product's or banner's template of its kind; "" means the default of that kind. */
export function TemplateSelect({ kind, value, onChange, hint }: { kind: TemplateKind; value: string; onChange: (id: string) => void; hint?: string }) {
  const list = useListTemplates();
  const def = list.data?.find((t) => t.isDefault && t.kind === kind);
  const usable = list.data?.filter((t) => t.kind === kind && !t.archived && !t.isDefault) ?? [];
  const current = list.data?.find((t) => t.id === value);
  return (
    <div className="grid gap-1.5">
      <Select label="Template" value={value} onChange={(e) => onChange(e.target.value)}>
        <option value="">Theo mặc định{def && def.name !== "Mặc định" ? ` (${def.name})` : ""}</option>
        {usable.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
        {current?.archived && <option value={current.id}>{current.name} (đã lưu trữ)</option>}
      </Select>
      {hint && <p className="text-xs text-muted">{hint}</p>}
    </div>
  );
}
