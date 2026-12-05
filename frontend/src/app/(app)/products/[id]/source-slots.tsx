"use client";

import { useState, type DragEvent } from "react";
import { useDeleteSource, useUploadSource } from "@/shared/api/generated/api";
import type { Product, Source } from "@/shared/api/generated/model";
import { Alert, errorMessage } from "@/shared/ui/ui";

const ACCEPT = "image/jpeg,image/png,image/webp,image/gif,image/tiff";
const formatBytes = (n: number) => (n > 1 << 20 ? `${(n / (1 << 20)).toFixed(1)} MB` : `${Math.round(n / 1024)} KB`);

/** One slot per scene plus "source" (fallback used by scenes without their own photo). */
export function SourceSlots({ product, onChange }: { product: Product; onChange: (p: Product) => void }) {
  const hasFallback = product.sources.some((s) => s.scene === "source");
  const own = (scene: string) => product.sources.some((s) => s.scene === scene);
  // Photo tiles first; scenes riding on the shared photo collapse into one-line rows under them.
  const tiles = ["source", ...product.scenes.filter((s) => own(s) || !hasFallback)];
  const rows = product.scenes.filter((s) => !own(s) && hasFallback);
  const slot = (scene: string) => (
    <Slot key={scene} product={product} scene={scene} source={product.sources.find((s) => s.scene === scene)}
      fallbackOk={scene !== "source" && hasFallback} onChange={onChange} />
  );
  return (
    <section className="@container">
      <h2 className="text-lg font-semibold tracking-tight">Ảnh gốc</h2>
      <p className="mt-1 max-w-[70ch] text-sm text-muted">
        AI giữ nguyên góc máy của ảnh gốc, nên mỗi scene cần ảnh chụp đúng góc đó. Ô &quot;Ảnh chung&quot; dùng cho mọi scene chưa có ảnh riêng.
        Hàng phải lộ trọn, không bị tay hay vật khác che.
      </p>
      <div className="mt-4 grid grid-cols-2 gap-4 @3xl:grid-cols-3">{tiles.map(slot)}</div>
      {rows.length > 0 && <div className="mt-3 grid gap-2">{rows.map(slot)}</div>}
    </section>
  );
}

function Slot({ product, scene, source, fallbackOk, onChange }: {
  product: Product; scene: string; source?: Source; fallbackOk: boolean; onChange: (p: Product) => void;
}) {
  const upload = useUploadSource({ mutation: { onSuccess: onChange } });
  const remove = useDeleteSource({ mutation: { onSuccess: onChange } });
  const [over, setOver] = useState(false);
  const send = (file?: File) => file && upload.mutate({ id: product.id, scene, data: { file } });
  const drop = (e: DragEvent) => { e.preventDefault(); setOver(false); send(e.dataTransfer.files[0]); };
  const title = scene === "source" ? "Ảnh chung" : `Scene ${scene}`;

  if (!source && fallbackOk) {
    return (
      <div className="grid gap-1">
        <label onDragOver={(e) => { e.preventDefault(); setOver(true); }} onDragLeave={() => setOver(false)} onDrop={drop}
          className={`flex h-11 cursor-pointer items-center justify-between gap-3 rounded-lg border border-dashed px-3 text-sm transition hover:border-accent/60
            ${over ? "border-accent ring-4 ring-accent-soft" : "border-line"}`}>
          <input type="file" accept={ACCEPT} className="sr-only" disabled={upload.isPending} onChange={(e) => { send(e.target.files?.[0]); e.target.value = ""; }} />
          <span className="min-w-0 truncate"><span className="font-medium">{title}</span> <span className="text-muted">dùng ảnh chung</span></span>
          <span className="shrink-0 text-xs text-muted">{upload.isPending ? "Đang tải lên…" : "Thêm ảnh riêng"}</span>
        </label>
        <Alert>{errorMessage(upload.error)}</Alert>
      </div>
    );
  }

  return (
    <div className="grid content-start gap-2">
      <div className="flex min-h-5 items-baseline justify-between gap-2">
        <h3 className="truncate text-sm font-medium">{title}</h3>
        {source && <span className="shrink-0 text-xs tabular-nums text-muted" title={formatBytes(source.bytes)}>{source.width}×{source.height}</span>}
      </div>
      <label onDragOver={(e) => { e.preventDefault(); setOver(true); }} onDragLeave={() => setOver(false)} onDrop={drop}
        className={`relative grid aspect-[4/3] cursor-pointer place-items-center overflow-hidden rounded-xl border bg-surface text-center text-sm shadow-card transition hover:border-accent/60
          ${over ? "border-accent ring-4 ring-accent-soft" : source ? "border-line" : "border-dashed border-line bg-surface-2"}`}>
        <input type="file" accept={ACCEPT} className="sr-only" disabled={upload.isPending} onChange={(e) => { send(e.target.files?.[0]); e.target.value = ""; }} />
        {source ? <img src={source.thumbUrl} alt={`${product.name}, ${title}`} className="absolute inset-0 h-full w-full object-contain" />
          : <span className="px-6 text-muted">
              {upload.isPending ? "Đang tải lên…" : "Kéo thả ảnh vào đây hoặc bấm để chọn"}
              <span className="mt-1 block text-xs">JPG, PNG, WebP, GIF, TIFF, tối đa 20 MB</span>
            </span>}
        {source && upload.isPending && <span className="absolute inset-0 grid place-items-center bg-background/70">Đang tải lên…</span>}
      </label>
      {source && (
        <div className="flex justify-between gap-3 whitespace-nowrap text-xs">
          <a href={source.url} target="_blank" rel="noreferrer" className="text-muted hover:text-foreground">Xem ảnh gốc</a>
          <button type="button" className="text-danger hover:underline" disabled={remove.isPending}
            onClick={() => { if (confirm(`Gỡ ${title.toLowerCase()} của "${product.name}"?`)) remove.mutate({ id: product.id, scene }); }}>Gỡ ảnh</button>
        </div>
      )}
      <Alert>{errorMessage(upload.error ?? remove.error)}</Alert>
    </div>
  );
}
