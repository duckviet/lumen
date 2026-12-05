"use client";

import { useState, type DragEvent } from "react";
import { useDeleteSource, useUploadSource } from "@/shared/api/generated/api";
import type { Product, Source } from "@/shared/api/generated/model";
import { Alert, errorMessage } from "@/shared/ui/ui";

const ACCEPT = "image/jpeg,image/png,image/webp,image/gif,image/tiff";
const formatBytes = (n: number) => (n > 1 << 20 ? `${(n / (1 << 20)).toFixed(1)} MB` : `${Math.round(n / 1024)} KB`);

/** One slot per scene plus "source" (fallback used by scenes without their own photo). */
export function SourceSlots({ product, onChange }: { product: Product; onChange: (p: Product) => void }) {
  const slots = ["source", ...product.scenes];
  const hasFallback = product.sources.some((s) => s.scene === "source");
  return (
    <section>
      <h2 className="text-lg font-semibold tracking-tight">Ảnh gốc</h2>
      <p className="mt-1 max-w-[70ch] text-sm text-muted">
        AI giữ nguyên góc máy của ảnh gốc, nên mỗi scene cần ảnh chụp đúng góc đó. Ô &quot;Ảnh chung&quot; dùng cho mọi scene chưa có ảnh riêng.
        Hàng phải lộ trọn, không bị tay hay vật khác che.
      </p>
      <div className="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {slots.map((scene) => (
          <Slot key={scene} product={product} scene={scene} source={product.sources.find((s) => s.scene === scene)}
            fallbackOk={scene !== "source" && hasFallback} onChange={onChange} />
        ))}
      </div>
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

  return (
    <div className="grid content-start gap-2">
      <div className="flex h-5 items-center justify-between gap-2">
        <h3 className="text-sm font-medium">{title}</h3>
        {source && <span className="text-xs text-muted">{source.width}×{source.height} · {formatBytes(source.bytes)}</span>}
      </div>
      <label onDragOver={(e) => { e.preventDefault(); setOver(true); }} onDragLeave={() => setOver(false)} onDrop={drop}
        className={`relative grid ${!source && fallbackOk ? "h-20" : "aspect-[4/3]"} cursor-pointer place-items-center overflow-hidden rounded-xl border bg-surface text-center text-sm shadow-card transition hover:border-accent/60
          ${over ? "border-accent ring-4 ring-accent-soft" : source ? "border-line" : "border-dashed border-line bg-surface-2"}`}>
        <input type="file" accept={ACCEPT} className="sr-only" disabled={upload.isPending} onChange={(e) => { send(e.target.files?.[0]); e.target.value = ""; }} />
        {source ? <img src={source.thumbUrl} alt={`${product.name}, ${title}`} className="absolute inset-0 h-full w-full object-contain" />
          : <span className="px-6 text-muted">
              {upload.isPending ? "Đang tải lên…" : fallbackOk ? "Đang dùng ảnh chung" : "Kéo thả ảnh vào đây hoặc bấm để chọn"}
              <span className="mt-1 block text-xs">{fallbackOk ? "Kéo thả hoặc bấm để thêm ảnh riêng cho góc này" : "JPG, PNG, WebP, GIF, TIFF · tối đa 20 MB"}</span>
            </span>}
        {source && upload.isPending && <span className="absolute inset-0 grid place-items-center bg-background/70">Đang tải lên…</span>}
      </label>
      {source && (
        <div className="flex justify-between gap-3 text-xs">
          <a href={source.url} target="_blank" rel="noreferrer" className="text-muted hover:text-foreground">Xem ảnh gốc</a>
          <button type="button" className="text-danger hover:underline" disabled={remove.isPending}
            onClick={() => { if (confirm(`Gỡ ${title.toLowerCase()} của "${product.name}"?`)) remove.mutate({ id: product.id, scene }); }}>Gỡ ảnh</button>
        </div>
      )}
      <Alert>{errorMessage(upload.error ?? remove.error)}</Alert>
    </div>
  );
}
