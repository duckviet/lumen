"use client";

import Link from "next/link";
import { useState, type FormEvent } from "react";
import { useGetBrandKit, useGetDefaultBrandKit } from "@/shared/api/generated/api";
import { TemplateSelect, useTemplateFor } from "../templates/use-template";
import type { ProductInput } from "@/shared/api/generated/model";
import { Alert, Button, Field, Select, TextArea, errorMessage } from "@/shared/ui/ui";

/** "Ốc hương Phan Rang" -> "oc-huong-phan-rang", within the SKU pattern. */
export const skuOf = (name: string) =>
  name.normalize("NFD").replace(/[\u0300-\u036f]/g, "").replace(/đ/gi, "d").toLowerCase()
    .replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "").slice(0, 81);

const lines = (s: string) => s.split("\n").map((l) => l.trim()).filter(Boolean);

// Stored values stay the slugs earlier products already use.
export const TYPES = [["song", "Tươi sống"], ["dong_lanh", "Đông lạnh"]] as const;

/** Create and edit share this form; the SKU field only exists on create (it names R2 keys and exports). */
export function ProductForm({ initial, isNew, pending, error, submitLabel, onSubmit }: {
  initial: ProductInput & { sku?: string };
  isNew: boolean;
  pending: boolean;
  error: unknown;
  submitLabel: string;
  onSubmit: (input: ProductInput) => void;
}) {
  const [f, setF] = useState({
    sku: initial.sku ?? "",
    name: initial.name,
    subject: initial.subject ?? "",
    type: initial.type ?? "",
    locks: (initial.locks ?? []).join("\n"),
    accessories: initial.accessories ?? "",
    templateId: initial.templateId ?? "",
  });
  // SKU follows the name until the user types into it.
  const [skuEdited, setSkuEdited] = useState(!!initial.sku);
  const [scenes, setScenes] = useState<string[]>(initial.scenes ?? []);
  const template = useTemplateFor("product", f.templateId);
  const known = template.data?.body.scenes ?? [];
  const toggle = (name: string) => setScenes(scenes.includes(name) ? scenes.filter((s) => s !== name) : [...scenes, name]);
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value });

  const submit = (e: FormEvent) => {
    e.preventDefault();
    onSubmit({ sku: f.sku, name: f.name, subject: f.subject, type: f.type, locks: lines(f.locks), accessories: f.accessories, scenes, templateId: f.templateId || null });
  };

  return (
    <form onSubmit={submit} className="@container grid gap-5">
      <div className="grid gap-5 @xl:grid-cols-2 @xl:items-start">
        <Field label="Tên sản phẩm" required value={f.name} placeholder="Ví dụ: Cua thịt Cà Mau"
          onChange={(e) => setF({ ...f, name: e.target.value, ...(isNew && !skuEdited && { sku: skuOf(e.target.value) }) })} />
        {isNew && (
          <Field label="SKU" required pattern="[a-z0-9][a-z0-9\-]{1,80}" value={f.sku} onChange={(e) => { setSkuEdited(e.target.value !== ""); set("sku")(e); }}
            hint="Tự tạo từ tên, sửa được. Chữ thường không dấu, số và '-'. Không đổi được sau khi tạo." placeholder="cua-thit-ca-mau" />
        )}
        <Field label="Chủ thể (tiếng Anh)" value={f.subject} onChange={set("subject")} placeholder="Ví dụ: live mud crabs" hint="Cụm danh từ đưa vào prompt" />
        <Select label="Loại" value={f.type} onChange={set("type")}>
          <option value="">Chưa phân loại</option>
          {TYPES.map(([v, label]) => <option key={v} value={v}>{label}</option>)}
          {f.type && !TYPES.some(([v]) => v === f.type) && <option value={f.type}>{f.type}</option>}
        </Select>
        <TemplateSelect kind="product" value={f.templateId} onChange={(templateId) => setF({ ...f, templateId })} hint="Phong cách ảnh và danh sách scene lấy từ template này." />
        <KitOf brandKitId={template.data?.brandKitId} templateId={template.data?.id} />
      </div>
      <TextArea label="Fidelity locks" rows={6} value={f.locks} onChange={set("locks")}
        hint="Mỗi dòng một ràng buộc AI phải giữ đúng như ảnh gốc: số con, màu vỏ, hoa văn, dây buộc, tư thế."
        placeholder={"Ví dụ:\nexactly three crabs in the bamboo basket\nglossy dark olive-green shells, raw live color, NOT cooked orange-red"} />
      <div className="grid gap-5 @xl:grid-cols-2 @xl:items-start">
        <Field label="Phụ kiện" value={f.accessories} onChange={set("accessories")} placeholder="Ví dụ: crushed ice and a few kumquat halves" />
        <fieldset className="grid gap-1.5">
          <legend className="mb-1.5 text-sm font-medium">Scene</legend>
          <div className="flex flex-wrap gap-2">
            {known.map((s) => (
              <label key={s.name} className={`flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 text-sm ${scenes.includes(s.name) ? "border-accent bg-surface" : "border-line"}`}>
                <input type="checkbox" className="accent-[var(--accent)]" checked={scenes.includes(s.name)} onChange={() => toggle(s.name)} />
                {s.name}
              </label>
            ))}
            {scenes.filter((s) => !known.some((k) => k.name === s)).map((s) => (
              <button key={s} type="button" onClick={() => toggle(s)} className="rounded-lg border border-danger/40 px-3 py-2 text-sm text-danger">{s} (không còn trong template, bấm để bỏ)</button>
            ))}
          </div>
          <p className="text-xs text-muted">Chỉ chọn scene có ảnh gốc chụp đúng góc đó.</p>
        </fieldset>
      </div>
      <Alert>{errorMessage(error)}</Alert>
      <Button type="submit" disabled={pending} className="justify-self-start">{pending ? "Đang lưu…" : submitLabel}</Button>
    </form>
  );
}

/** Design tokens (colors, fonts, logo) come from the template's brand kit; picked by choosing the template. */
function KitOf({ brandKitId, templateId }: { brandKitId?: string | null; templateId?: string }) {
  const own = useGetBrandKit(brandKitId ?? "", { query: { enabled: !!brandKitId } });
  const builtin = useGetDefaultBrandKit({ query: { enabled: !brandKitId } });
  const kit = brandKitId ? own.data : builtin.data;
  return (
    <div className="grid gap-1.5">
      <span className="text-sm font-medium">Brand kit</span>
      <div className="flex h-10 items-center gap-3 rounded-lg border border-line bg-surface px-3 text-sm">
        <span className="flex -space-x-1" aria-hidden>
          {kit && Object.values(kit.body.colors).map((c, i) => <span key={i} className="size-5 rounded-full border-2 border-surface" style={{ background: c }} />)}
        </span>
        {kit ? (brandKitId ? <Link href={`/brand/${brandKitId}`} className="truncate hover:underline">{kit.name}</Link> : <span className="truncate">{kit.name}</span>) : <span className="text-muted">…</span>}
      </div>
      <p className="text-xs text-muted">
        Màu, font, logo theo template. {templateId && <Link href={`/templates/${templateId}`} className="underline">Đổi brand kit ở template</Link>}
      </p>
    </div>
  );
}
