import { useState } from "react";
import { PlusIcon, XIcon } from "@phosphor-icons/react";

const MAX = 20; // the server rejects longer checklists

/** A checklist shown the way the reviewer sees it: one checkbox row per item, edited in place. */
export function ChecklistEditor({ label, items, canEdit, onChange }: { label: string; items: string[]; canEdit: boolean; onChange: (items: string[]) => void }) {
  const [adding, setAdding] = useState("");
  const add = () => {
    const text = adding.trim();
    if (!text || items.length >= MAX) return;
    onChange([...items, text]);
    setAdding("");
  };
  return (
    <section className="grid gap-3">
      <h3 className="text-sm font-medium">{label} <span className="font-normal text-muted">{items.length}/{MAX}</span></h3>
      <ul className="grid gap-px overflow-hidden rounded-xl border border-line bg-line">
        {items.map((item, i) => (
          <li key={i} className="flex min-h-11 items-center gap-3 bg-surface pl-4 pr-1.5">
            <span aria-hidden="true" className="size-4 shrink-0 rounded border-2 border-muted/50" />
            <input aria-label={`${label}, mục ${i + 1}`} value={item} disabled={!canEdit}
              onChange={(e) => onChange(items.map((x, j) => (j === i ? e.target.value : x)))}
              onBlur={() => { if (!item.trim()) onChange(items.filter((_, j) => j !== i)); }} // an empty item would fail validation on save
              className="min-w-0 flex-1 bg-transparent py-2.5 text-sm outline-none" />
            {canEdit && (
              <button type="button" aria-label={`Xoá mục "${item}"`} onClick={() => onChange(items.filter((_, j) => j !== i))}
                className="grid size-8 shrink-0 place-items-center rounded-md text-muted hover:bg-background hover:text-danger">
                <XIcon size={14} />
              </button>
            )}
          </li>
        ))}
        {canEdit && items.length < MAX && (
          <li className="flex min-h-11 items-center gap-3 bg-surface pl-4 pr-1.5">
            <PlusIcon size={16} aria-hidden="true" className="shrink-0 text-muted" />
            <input aria-label={`Thêm mục vào ${label}`} value={adding} placeholder="Thêm mục, Enter để lưu"
              onChange={(e) => setAdding(e.target.value)} onBlur={add}
              onKeyDown={(e) => { if (e.key === "Enter") { e.preventDefault(); add(); } }}
              className="min-w-0 flex-1 bg-transparent py-2.5 text-sm outline-none placeholder:text-muted" />
          </li>
        )}
        {items.length === 0 && !canEdit && <li className="bg-surface px-4 py-3 text-sm text-muted">Chưa có mục nào.</li>}
      </ul>
    </section>
  );
}
