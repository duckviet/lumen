"use client";

import { useState, type FormEvent } from "react";
import { useListProducts } from "@/shared/api/generated/api";
import type { BannerInput, BannerText, Layout } from "@/shared/api/generated/model";
import { TemplateSelect, useTemplateFor } from "../templates/use-template";
import { Alert, Button, Field, Select, TextArea, errorMessage } from "@/shared/ui/ui";

export const TEXT_FIELDS: [keyof BannerText, string, string][] = [
  ["tagline", "Tagline (chữ viết tay)", "Hải sản tử tế cho bữa ăn tử tế"],
  ["headline", "Tiêu đề", "Khai trương cửa hàng"],
  ["subline", "Dòng phụ", "Giảm 20% từ 20/11 - 20/12"],
  ["cta", "Nút", "Mua ngay"],
  ["note", "Ghi chú nhỏ", "Áp dụng nội thành TP.HCM"],
];

/** Shows where text goes (gold) and what survives the site's crops (dashed). Mirrors the server geometry. */
export function LayoutPreview({ layout }: { layout: Layout }) {
  const r = layout.width / layout.height;
  let fw = 1, fh = 1;
  for (const [aw, ah] of layout.alsoShownAt ?? []) {
    const a = aw / ah;
    if (a < r) fw = Math.min(fw, a / r); else fh = Math.min(fh, r / a);
  }
  const z = layout.textZone;
  return (
    <figure className="grid gap-1">
      <div className="relative overflow-hidden rounded-lg border border-line bg-[#0e243d]" style={{ aspectRatio: `${layout.width} / ${layout.height}` }}>
        {layout.overlay && z && <span className="absolute rounded-sm bg-accent/35" style={{ left: `${z.x}%`, top: `${z.y}%`, width: `${z.w}%`, height: `${z.h}%` }} />}
        {(fw < 1 || fh < 1) && <span className="absolute rounded-sm border border-dashed border-white/80"
          style={{ left: `${(1 - fw) * 50}%`, top: `${(1 - fh) * 50}%`, width: `${fw * 100}%`, height: `${fh * 100}%` }} />}
      </div>
      <figcaption className="text-xs text-muted">
        {layout.width}×{layout.height}{layout.overlay ? " · vàng: vùng chữ" : " · không có chữ"}
        {(fw < 1 || fh < 1) && ` · nét đứt: còn thấy khi site crop ${(layout.alsoShownAt ?? []).map((a) => a.join(":")).join(", ")}`}
      </figcaption>
    </figure>
  );
}

export function BannerForm({ initial, isNew, pending, error, submitLabel, onSubmit }: {
  initial: BannerInput; isNew: boolean; pending: boolean; error: unknown; submitLabel: string; onSubmit: (b: BannerInput) => void;
}) {
  const products = useListProducts();
  const [f, setF] = useState<BannerInput>({ productIds: [], text: {}, scene: "", ...initial });
  const template = useTemplateFor("banner", f.templateId);
  const layouts = template.data?.body.layouts ?? [];
  const layout = layouts.find((l) => l.name === f.layout) ?? (f.layout ? undefined : layouts[0]);
  const ids = f.productIds ?? [];
  const toggle = (id: string) => setF({ ...f, productIds: ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id].slice(0, 4) });

  const submit = (e: FormEvent) => {
    e.preventDefault();
    onSubmit({ ...f, layout: layout?.name ?? f.layout ?? "", templateId: f.templateId || null });
  };

  return (
    <form onSubmit={submit} className="grid gap-6">
      <div className="grid gap-5 md:grid-cols-2 md:items-start">
        {isNew && <Field label="Mã banner" required pattern="[a-z0-9][a-z0-9\-]{1,80}" value={f.slug ?? ""} placeholder="Ví dụ: khai-truong"
          hint="Chữ thường không dấu, số và '-'. Dùng để đặt tên file xuất, không đổi được." onChange={(e) => setF({ ...f, slug: e.target.value })} />}
        <Field label="Tên banner" required value={f.title} placeholder="Ví dụ: Khai trương cửa hàng" onChange={(e) => setF({ ...f, title: e.target.value })} />
        <TemplateSelect kind="banner" value={f.templateId ?? ""} onChange={(templateId) => setF({ ...f, templateId })} hint="Phong cách, layout và brand kit (màu, font, logo) lấy từ template này." />
        <Select label="Layout" value={layout?.name ?? f.layout} onChange={(e) => setF({ ...f, layout: e.target.value })}>
          {!layout && f.layout && <option value={f.layout}>{f.layout} (không còn trong template)</option>}
          {layouts.map((l) => <option key={l.name} value={l.name}>{l.name} · {l.width}×{l.height}{l.overlay ? "" : " · không chữ"}</option>)}
        </Select>
        {layout && <LayoutPreview layout={layout} />}
      </div>
      <TextArea label="Ảnh thể hiện gì" rows={3} value={f.scene ?? ""} onChange={(e) => setF({ ...f, scene: e.target.value })}
        placeholder="Ví dụ: A lavish platter of raw seafood on crushed ice with lemon slices, glowing gold light ribbons."
        hint="Mô tả cảnh bằng tiếng Anh sẽ ổn định hơn. Không ghi chữ cần in lên banner ở đây: chữ nhập ở bên dưới." />
      <fieldset className="grid gap-2">
        <legend className="mb-1 text-sm font-medium">Sản phẩm tham chiếu (tối đa 4)</legend>
        <p className="text-xs text-muted">Ảnh gốc và locks của sản phẩm được gửi kèm để hải sản trong banner giống hàng thật. Bỏ trống cho banner không khí chung.</p>
        <div className="flex flex-wrap gap-2">
          {products.data?.map((p) => (
            <label key={p.id} className={`flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 text-sm ${ids.includes(p.id) ? "border-accent bg-surface" : "border-line"}`}>
              <input type="checkbox" className="accent-[var(--accent)]" checked={ids.includes(p.id)} disabled={!ids.includes(p.id) && ids.length >= 4} onChange={() => toggle(p.id)} />
              {p.name}
            </label>
          ))}
          {products.data?.length === 0 && <p className="text-sm text-muted">Chưa có sản phẩm.</p>}
        </div>
      </fieldset>
      {layout?.overlay !== false && (
        <fieldset className="grid gap-4">
          <legend className="mb-1 text-sm font-medium">Chữ trên banner</legend>
          <p className="text-xs text-muted">Vẽ bằng font thật, đúng dấu tiếng Việt. Sửa chữ không cần tạo ảnh lại.</p>
          <div className="grid gap-4 md:grid-cols-2 md:items-start">
            {TEXT_FIELDS.map(([k, label, ph]) => (
              <Field key={k} label={label} value={f.text?.[k] ?? ""} placeholder={`Ví dụ: ${ph}`} onChange={(e) => setF({ ...f, text: { ...f.text, [k]: e.target.value } })} />
            ))}
          </div>
        </fieldset>
      )}
      <Alert>{errorMessage(error)}</Alert>
      <Button type="submit" disabled={pending || !layouts.length} className="justify-self-start">{pending ? "Đang lưu…" : submitLabel}</Button>
    </form>
  );
}
