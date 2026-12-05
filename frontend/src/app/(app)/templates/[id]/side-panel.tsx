import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import {
  getGetTemplateByIdQueryKey, getListTemplatePreviewsQueryKey, getListTemplatesQueryKey, useEstimateTemplatePreview, useGenerateTemplatePreview,
  useGetTemplateVersionById, useListProducts, useListTemplatePreviews, useListTemplateVersionsById, usePreviewTemplatePrompt, useSetTemplateCover,
} from "@/shared/api/generated/api";
import type { Generation, Template } from "@/shared/api/generated/model";
import { diffLines } from "@/shared/lib/diff";
import { Alert, Button, errorMessage } from "@/shared/ui/ui";

const usd = (n: number) => `$${n.toFixed(n < 1 ? 3 : 2)}`;
export const pretty = (t: Template) => JSON.stringify(t, null, 2);
const selectClass = "h-10 w-full rounded-lg border border-line bg-surface px-2 text-sm";

/** Shared by the prompt preview and the preview images: a product with locks, and one of the draft's scenes. */
export function useSample(draft: Template) {
  const products = useListProducts();
  const usable = products.data?.filter((p) => p.locks.length > 0) ?? [];
  const [productId, setProductId] = useState("");
  const [scene, setScene] = useState("");
  const pid = usable.some((p) => p.id === productId) ? productId : usable[0]?.id ?? "";
  const sc = draft.scenes.some((s) => s.name === scene) ? scene : draft.scenes[0]?.name ?? "";
  return { products, usable, pid, sc, setProductId, setScene };
}
type Sample = ReturnType<typeof useSample>;

export function SamplePicker({ s, draft }: { s: Sample; draft: Template }) {
  if (s.products.data && s.usable.length === 0) return <p className="text-sm text-muted">Cần một sản phẩm đã có locks (số con, màu, cách buộc) để xem thử.</p>;
  return (
    <div className="grid grid-cols-2 gap-3">
      <select aria-label="Sản phẩm mẫu" className={selectClass} value={s.pid} onChange={(e) => s.setProductId(e.target.value)}>
        {s.usable.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
      </select>
      <select aria-label="Scene" className={selectClass} value={s.sc} onChange={(e) => s.setScene(e.target.value)}>
        {draft.scenes.map((x) => <option key={x.name} value={x.name}>{x.name || "(chưa đặt tên)"}</option>)}
      </select>
    </div>
  );
}

/** Final prompt of the unsaved draft; `onBrand` receives the brand block the kit and style wrote. */
export function PromptPreview({ id, draft, s, onBrand }: { id: string; draft: Template; s: Sample; onBrand: (b: string) => void }) {
  const preview = usePreviewTemplatePrompt({ mutation: { onSuccess: (r) => onBrand(r.brand) } });
  const key = JSON.stringify([draft, s.pid, s.sc]);
  useEffect(() => {
    if (!s.pid || !s.sc) return;
    const t = setTimeout(() => preview.mutate({ id, data: { body: draft, productId: s.pid, scene: s.sc } }), 400);
    return () => clearTimeout(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- key captures draft, product and scene
  }, [key]);
  return (
    <details className="group grid gap-3">
      <summary className="cursor-pointer text-sm font-semibold">Xem prompt gửi cho AI</summary>
      <Alert>{errorMessage(preview.error)}</Alert>
      {preview.data && <pre className={`mt-3 max-h-80 overflow-auto whitespace-pre-wrap rounded-lg border border-line bg-surface p-3 text-xs leading-relaxed ${preview.isPending ? "opacity-60" : ""}`}>{preview.data.prompt}</pre>}
    </details>
  );
}

/**
 * Preview images ("Minh hoạ") of the unsaved draft with a real product. Each keeps the body it was made from:
 * picking one restores that setting. Drafts only; never delivered or reviewed.
 */
export function PreviewImages({ id, draft, s, canEdit, coverUrl, onRestore }: {
  id: string; draft: Template; s: Sample; canEdit: boolean; coverUrl: string; onRestore: (t: Template) => void;
}) {
  const qc = useQueryClient();
  const [variants, setVariants] = useState(1);
  const [open, setOpen] = useState<string>();
  const list = useListTemplatePreviews(id, {
    query: { refetchInterval: (q) => (q.state.data?.some((g) => g.status === "queued" || g.status === "running") ? 2000 : false) },
  });
  const estimate = useEstimateTemplatePreview();
  const generate = useGenerateTemplatePreview({ mutation: { onSuccess: () => qc.invalidateQueries({ queryKey: getListTemplatePreviewsQueryKey(id) }) } });
  const cover = useSetTemplateCover({ mutation: { onSuccess: () => {
    qc.invalidateQueries({ queryKey: getGetTemplateByIdQueryKey(id) });
    qc.invalidateQueries({ queryKey: getListTemplatesQueryKey() });
  } } });
  const request = { quality: "draft" as const, productId: s.pid, body: draft, scenes: s.sc ? [s.sc] : [], variants };
  const key = JSON.stringify(request);
  const ready = !!s.pid && !!s.sc;
  useEffect(() => {
    if (!ready || !canEdit) return;
    const t = setTimeout(() => estimate.mutate({ id, data: request }), 500);
    return () => clearTimeout(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- key captures the request
  }, [key, ready, canEdit]);
  const est = estimate.data;
  const overBudget = est ? est.monthSpentUsd + est.estimateUsd > est.budgetUsd : false;
  const allCached = !!est && est.estimateUsd === 0 && est.cached > 0; // same prompt already made: generating adds nothing
  const selected = list.data?.find((g) => g.id === open);

  return (
    <section className="grid gap-4">
      <div>
        <h2 className="text-lg font-semibold tracking-tight">Ảnh minh hoạ</h2>
        <p className="mt-1 text-sm text-muted">Thử setting đang sửa (chưa cần lưu) trên sản phẩm thật, chất lượng Nháp. Ảnh minh hoạ không vào trang Duyệt ảnh.</p>
      </div>
      <SamplePicker s={s} draft={draft} />
      {canEdit && ready && (
        <div className="grid gap-3 rounded-xl border border-line bg-surface p-4 shadow-card">
          <label className="flex items-center justify-between gap-3 text-sm">
            <span className="font-medium">Số ảnh</span>
            <select className="h-9 rounded-lg border border-line bg-background px-2" value={variants} onChange={(e) => setVariants(Number(e.target.value))}>
              {[1, 2, 3].map((n) => <option key={n} value={n}>{n}</option>)}
            </select>
          </label>
          {est && <p className="text-sm text-muted">Ước tính <span className="font-medium text-foreground">{usd(est.estimateUsd)}</span>{est.cached ? `, ${est.cached} ảnh đã có sẵn` : ""}. Tháng này {usd(est.monthSpentUsd)} / {usd(est.budgetUsd)}.</p>}
          {overBudget && <p className="text-sm text-danger">Vượt trần chi phí tháng.</p>}
          <Alert>{errorMessage(estimate.error ?? generate.error)}</Alert>
          <Button disabled={generate.isPending || overBudget || !est || allCached} onClick={() => generate.mutate({ id, data: request })}>
            {generate.isPending ? "Đang gửi…" : allCached ? "Đã có ảnh cho setting này" : `Tạo ảnh minh hoạ${est ? ` · ${usd(est.estimateUsd)}` : ""}`}
          </Button>
        </div>
      )}
      <Alert>{errorMessage(list.error ?? cover.error)}</Alert>
      {list.data?.length === 0 && <p className="text-sm text-muted">Chưa có ảnh minh hoạ nào.</p>}
      <ul className="grid grid-cols-3 gap-2">
        {list.data?.map((g) => (
          <li key={g.id}>
            <button type="button" onClick={() => setOpen(open === g.id ? undefined : g.id)} aria-pressed={open === g.id}
              className={`relative block aspect-square w-full overflow-hidden rounded-lg border bg-surface ${open === g.id ? "border-accent ring-2 ring-accent" : "border-line"}`}>
              {g.status === "done" && g.url
                ? <img src={g.url} alt={`Minh hoạ ${g.scene}`} loading="lazy" className="h-full w-full object-cover" />
                : <span className="grid h-full place-items-center p-1 text-center text-xs text-muted">{g.status === "failed" ? "Lỗi" : "Đang tạo…"}</span>}
            </button>
            {g.url && g.url === coverUrl && <span className="mt-1 block text-xs text-muted">Ảnh đại diện</span>}
          </li>
        ))}
      </ul>
      {selected && <PreviewDetail g={selected} draft={draft} canEdit={canEdit} isCover={selected.url === coverUrl} busy={cover.isPending}
        onRestore={onRestore} onCover={() => cover.mutate({ id, data: { generationId: selected.id } })} />}
    </section>
  );
}

function PreviewDetail({ g, draft, canEdit, isCover, busy, onRestore, onCover }: {
  g: Generation; draft: Template; canEdit: boolean; isCover: boolean; busy: boolean; onRestore: (t: Template) => void; onCover: () => void;
}) {
  const body = g.inputs?.body;
  const same = body ? pretty(body) === pretty(draft) : true;
  return (
    <div className="grid gap-3 rounded-xl border border-line bg-surface p-4">
      {g.url && <a href={g.url} target="_blank" rel="noreferrer"><img src={g.url} alt={`Minh hoạ ${g.scene}, cỡ lớn`} className="w-full rounded-lg" /></a>}
      <p className="text-sm text-muted">{g.inputs?.productName ?? "Sản phẩm"}, scene {g.scene}, {new Date(g.createdAt).toLocaleString("vi-VN")}.{g.error && ` Lỗi: ${g.error}`}</p>
      {canEdit && (
        <div className="flex flex-wrap gap-2">
          {body && <Button variant="secondary" disabled={same} onClick={() => onRestore(body)}>{same ? "Đang dùng setting này" : "Dùng lại setting của ảnh này"}</Button>}
          {g.status === "done" && <Button variant="ghost" disabled={isCover || busy} onClick={onCover}>{isCover ? "Đang là ảnh đại diện" : "Đặt làm ảnh đại diện"}</Button>}
        </div>
      )}
    </div>
  );
}

export function History({ id, draft, canEdit, onRestore }: { id: string; draft: Template; canEdit: boolean; onRestore: (t: Template, v: number) => void }) {
  const versions = useListTemplateVersionsById(id);
  const [selected, setSelected] = useState(0);
  const version = useGetTemplateVersionById(id, selected, { query: { enabled: selected > 0 } });
  const diff = useMemo(() => (version.data ? diffLines(pretty(draft), pretty(version.data.body)).filter((l) => l.kind !== "same") : []), [version.data, draft]);
  return (
    <details className="grid gap-3">
      <summary className="cursor-pointer text-sm font-semibold">Lịch sử version</summary>
      {versions.data?.length === 0 && <p className="mt-2 text-sm text-muted">Chưa lưu version nào.</p>}
      <ol className="mt-2 grid gap-1">
        {versions.data?.map((v) => (
          <li key={v.version}>
            <button type="button" onClick={() => setSelected(selected === v.version ? 0 : v.version)} aria-expanded={selected === v.version}
              className={`w-full rounded-lg px-3 py-2 text-left text-sm ${selected === v.version ? "bg-surface" : "hover:bg-surface"}`}>
              <span className="font-medium">v{v.version}</span> {v.note || <span className="text-muted">(không ghi chú)</span>}
              <span className="block text-xs text-muted">{v.author || "?"}, {new Date(v.createdAt).toLocaleString("vi-VN")}</span>
            </button>
          </li>
        ))}
      </ol>
      {version.data && (
        <div className="grid gap-2">
          <p className="text-xs text-muted">So với bản đang sửa: dòng <span className="text-danger">−</span> chỉ có ở bản đang sửa, <span className="text-success">+</span> chỉ có ở v{version.data.version}.</p>
          <pre className="max-h-72 overflow-auto rounded-lg border border-line bg-surface p-3 text-xs leading-relaxed">
            {diff.length === 0 ? "Không khác gì." : diff.map((l, i) => (
              <div key={i} className={l.kind === "add" ? "text-success" : "text-danger"}>{l.kind === "add" ? "+ " : "− "}{l.text}</div>
            ))}
          </pre>
          {canEdit && diff.length > 0 && <Button variant="secondary" className="justify-self-start" onClick={() => onRestore(version.data.body, version.data.version)}>Khôi phục v{version.data.version} vào bản đang sửa</Button>}
        </div>
      )}
    </details>
  );
}
