"use client";

import { useEffect, useRef, type ReactNode } from "react";
import { useListProducts, useListTemplates } from "@/shared/api/generated/api";
import type { Generation, GenerationInputs } from "@/shared/api/generated/model";
import { Badge, Button } from "@/shared/ui/ui";
import { TEXT_FIELDS } from "./banners/banner-form";
import { TYPES } from "./products/product-form";

type Kind = "product" | "banner";

const PRODUCT_FIELDS = [["name", "Tên sản phẩm"], ["subject", "Chủ thể (tiếng Anh)"], ["type", "Loại"], ["locks", "Fidelity locks"], ["accessories", "Phụ kiện"], ["scenes", "Scene"], ["templateId", "Template"]] as const;
const BANNER_FIELDS = [["title", "Tên banner"], ["layout", "Layout"], ["scene", "Ảnh thể hiện gì"], ["productIds", "Sản phẩm tham chiếu"], ["templateId", "Template"]] as const;

const usd = (n: number) => `$${n.toFixed(n < 1 ? 3 : 2)}`;
const same = (a: unknown, b: unknown) => JSON.stringify(a ?? "") === JSON.stringify(b ?? "");
const empty = (v: unknown) => v == null || v === "" || (Array.isArray(v) && v.length === 0);

/**
 * One generated image large, with what produced it: the form at queue time, the model and the prompt.
 * "Áp vào form" copies that form into the page's editor; saving stays a separate, human step.
 */
export function GenerationDialog({ g, kind, current, onApply, onClose }: {
  g: Generation; kind: Kind; current: GenerationInputs; onApply?: (inputs: GenerationInputs) => void; onClose: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const products = useListProducts({ query: { enabled: kind === "banner" } });
  const templates = useListTemplates();
  useEffect(() => { ref.current?.showModal(); }, []);
  const templateName = (id: unknown) => (id ? templates.data?.find((t) => t.id === id)?.name ?? "(template đã xoá)" : "Mặc định");

  const inputs = g.inputs;
  const productName = (id: string) => products.data?.find((p) => p.id === id)?.name ?? "(sản phẩm đã xoá)";
  const show = (key: string, v: unknown): ReactNode => {
    if (key === "templateId") return templateName(v);
    if (empty(v)) return <span className="text-muted">(trống)</span>;
    if (key === "type") return TYPES.find(([t]) => t === v)?.[1] ?? String(v);
    if (key === "locks") return <ol className="list-decimal pl-5">{(v as string[]).map((l) => <li key={l}>{l}</li>)}</ol>;
    if (key === "productIds") return (v as string[]).map(productName).join(", ");
    return Array.isArray(v) ? v.join(", ") : String(v);
  };
  const rows: { key: string; label: string; value: unknown; now: unknown }[] = !inputs ? [] : kind === "product"
    ? PRODUCT_FIELDS.map(([k, label]) => ({ key: k, label, value: inputs[k], now: current[k] }))
    : [
        ...BANNER_FIELDS.map(([k, label]) => ({ key: k, label, value: inputs[k], now: current[k] })),
        ...TEXT_FIELDS.map(([k, label]) => ({ key: k, label: `Chữ: ${label}`, value: inputs.text?.[k], now: current.text?.[k] })),
      ];
  const changed = rows.filter((r) => !same(r.value, r.now)).length;
  const apply = () => {
    if (!inputs) return;
    // Drop references to products deleted since, or the save would be rejected.
    const productIds = inputs.productIds?.filter((id) => products.data?.some((p) => p.id === id));
    onApply?.(kind === "banner" ? { ...inputs, productIds } : inputs);
    ref.current?.close();
  };
  const when = new Date(g.createdAt).toLocaleString("vi-VN", { dateStyle: "short", timeStyle: "short" });

  return (
    <dialog ref={ref} onClose={onClose} onClick={(e) => e.target === ref.current && ref.current.close()}
      aria-labelledby={`gen-${g.id}`}
      className="m-auto w-[min(1200px,96vw)] max-h-[94dvh] rounded-xl border border-line bg-background p-0 text-foreground backdrop:bg-black/80">
      <div className="grid gap-6 p-5 md:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <div className="grid content-start gap-3">
          <img src={g.renderUrl || g.url} alt={`${g.scene} v${g.variant}`} className="max-h-[70dvh] w-full rounded-lg object-contain" />
          <dl className="grid grid-cols-2 gap-x-4 gap-y-1 text-sm sm:grid-cols-3">
            <Meta label="Chất lượng">{g.quality === "final" ? "Final" : "Nháp"} · v{g.variant}</Meta>
            <Meta label="Model">{g.model}</Meta>
            <Meta label="Kích thước">{g.width}×{g.height}</Meta>
            <Meta label="Chi phí">{usd(g.costUsd)}</Meta>
            <Meta label="Tạo lúc">{when}</Meta>
            <Meta label="Template">{templateName(g.templateId)} · {g.templateVersion ? `v${g.templateVersion}` : "chưa lưu"}</Meta>
          </dl>
          <div className="flex gap-4 text-sm">
            <a href={g.renderUrl || g.url} target="_blank" rel="noreferrer" className="text-muted hover:text-foreground">Mở ảnh trong tab mới</a>
            <a href={g.url} target="_blank" rel="noreferrer" className="text-muted hover:text-foreground">Ảnh AI gốc</a>
          </div>
        </div>
        <div className="grid content-start gap-4">
          <div className="flex items-start justify-between gap-3">
            <div>
              <h2 id={`gen-${g.id}`} className="text-lg font-semibold">Form lúc tạo ảnh</h2>
              {inputs && <p className="text-sm text-muted">{changed === 0 ? "Giống form hiện tại." : `${changed} ô khác form hiện tại.`}</p>}
            </div>
            <Button variant="ghost" aria-label="Đóng" onClick={() => ref.current?.close()}>✕</Button>
          </div>
          {inputs ? (
            <dl className="grid gap-3 text-sm">
              {rows.map((r) => (
                <div key={r.key} className="grid gap-0.5">
                  <dt className="flex items-center gap-2 text-muted">{r.label}{!same(r.value, r.now) && <Badge tone="accent">khác hiện tại</Badge>}</dt>
                  <dd>{show(r.key, r.value)}</dd>
                </div>
              ))}
            </dl>
          ) : (
            <p className="rounded-lg border border-line bg-surface p-3 text-sm text-muted">Ảnh này được tạo trước khi Lumen lưu lại form, nên chỉ còn prompt bên dưới.</p>
          )}
          <details className="text-sm">
            <summary className="cursor-pointer text-muted hover:text-foreground">Prompt đã gửi cho model</summary>
            <pre className="mt-2 max-h-64 overflow-auto whitespace-pre-wrap rounded-lg border border-line bg-surface p-3 text-xs leading-relaxed">{g.prompt}</pre>
          </details>
          {inputs && onApply && (
            <div className="grid gap-1.5">
              <Button className="justify-self-start" disabled={changed === 0} onClick={apply}>Áp vào form</Button>
              <p className="text-xs text-muted">Chỉ điền vào form bên dưới, chưa lưu. Xem lại rồi bấm Lưu thay đổi.</p>
            </div>
          )}
        </div>
      </div>
    </dialog>
  );
}

function Meta({ label, children }: { label: string; children: ReactNode }) {
  return <div><dt className="text-xs text-muted">{label}</dt><dd className="truncate">{children}</dd></div>;
}
