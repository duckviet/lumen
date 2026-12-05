import { useGetTemplateById, useListTemplates } from "@/shared/api/generated/api";
import { Select } from "@/shared/ui/ui";

/** The template a product or banner uses: its own, else the workspace default. */
export function useTemplateFor(id?: string | null) {
  const list = useListTemplates();
  const tid = id || list.data?.find((t) => t.isDefault)?.id || "";
  const template = useGetTemplateById(tid, { query: { enabled: !!tid } });
  return { ...template, isPending: list.isPending || template.isPending, templates: list.data ?? [] };
}

/** Picks a product's or banner's template; "" means the workspace default. */
export function TemplateSelect({ value, onChange, hint }: { value: string; onChange: (id: string) => void; hint?: string }) {
  const list = useListTemplates();
  const def = list.data?.find((t) => t.isDefault);
  const usable = list.data?.filter((t) => !t.archived && !t.isDefault) ?? [];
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
