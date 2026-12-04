"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useRef, useState } from "react";
import { getListReviewItemsQueryKey, useDeleteReview, useGetMe, useListReviewItems, useReviewGeneration } from "@/shared/api/generated/api";
import type { ReviewItem } from "@/shared/api/generated/model";
import {Alert, Button, PageHeader, errorMessage} from "@/shared/ui/ui";

type Status = ReviewItem["status"] | "all";
const TABS: [Status, string][] = [["pending", "Chờ duyệt"], ["approved", "Đã duyệt"], ["rejected", "Bị loại"], ["all", "Tất cả"]];
const LABEL = { pending: "Chờ", approved: "Đã duyệt", rejected: "Loại" };

export default function ReviewPage() {
  const qc = useQueryClient();
  const items = useListReviewItems({ status: "all" });
  const me = useGetMe();
  const isAdmin = me.data?.role === "admin";
  const [tab, setTab] = useState<Status>("pending");
  const [currentId, setCurrentId] = useState<string | null>(null);
  const [ticks, setTicks] = useState<Record<string, Set<string>>>({});
  const compare = useRef<HTMLDialogElement>(null);
  const refresh = () => qc.invalidateQueries({ queryKey: getListReviewItemsQueryKey({ status: "all" }) });
  const review = useReviewGeneration({ mutation: { onSuccess: refresh } });
  const undo = useDeleteReview({ mutation: { onSuccess: refresh } });

  const visible = useMemo(() => (items.data ?? []).filter((it) => tab === "all" || it.status === tab), [items.data, tab]);
  const groups = useMemo(() => {
    const m = new Map<string, ReviewItem[]>();
    for (const it of visible) m.set(`${it.ownerId}|${it.scene}`, [...(m.get(`${it.ownerId}|${it.scene}`) ?? []), it]);
    return [...m.values()];
  }, [visible]);
  const flat = groups.flat();
  const cur = flat.find((it) => it.generationId === currentId) ?? flat[0];
  const checklist = cur?.checklist ?? []; // product, banner and cover images are judged on different things
  const checks = cur ? (ticks[cur.generationId] ?? new Set(cur.checks)) : new Set<string>();
  const allTicked = checklist.every((c) => checks.has(c));
  const busy = review.isPending || undo.isPending;

  const toggle = (c: string) => {
    if (!cur) return;
    const next = new Set(checks);
    if (next.has(c)) next.delete(c); else next.add(c);
    setTicks({ ...ticks, [cur.generationId]: next });
  };
  const decide = (status: "approved" | "rejected") => {
    if (!cur || !isAdmin || busy || (status === "approved" && !allTicked)) return;
    review.mutate({ id: cur.generationId, data: { status, checks: [...checks] } });
  };
  const move = (dx: number, dy: number) => {
    if (!cur) return;
    if (dy) {
      const gi = groups.findIndex((g) => g.includes(cur));
      const vi = groups[gi].indexOf(cur);
      const g = groups[Math.max(0, Math.min(groups.length - 1, gi + dy))];
      setCurrentId(g[Math.min(vi, g.length - 1)].generationId);
    } else {
      const i = flat.indexOf(cur);
      setCurrentId(flat[Math.max(0, Math.min(flat.length - 1, i + dx))].generationId);
    }
  };

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.metaKey || e.ctrlKey || e.altKey || (e.target as HTMLElement).closest("input, textarea, select")) return;
      if (compare.current?.open) return;
      const k = e.key.toLowerCase();
      if (k === "arrowright") move(1, 0);
      else if (k === "arrowleft") move(-1, 0);
      else if (k === "arrowdown") move(0, 1);
      else if (k === "arrowup") move(0, -1);
      else if (k === "a") decide("approved");
      else if (k === "r") decide("rejected");
      else if (k === "u" && cur && isAdmin && cur.status !== "pending") undo.mutate({ id: cur.generationId });
      else if (k === "enter") compare.current?.showModal();
      else if (/^[1-9]$/.test(k) && checklist[Number(k) - 1]) toggle(checklist[Number(k) - 1]);
      else return;
      e.preventDefault();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });

  if (items.isError) return <Alert>{errorMessage(items.error)}</Alert>;
  return (
    <div className="grid gap-6">
      <PageHeader title="Duyệt ảnh" description={<>Ảnh final đã render. Duyệt xong ảnh được lưu lên R2 với tên chuẩn theo SKU hoặc mã banner. Khung nét đứt là vùng còn thấy khi site crop.{!isAdmin && " Chỉ admin được duyệt."}</>} actions={
        <div className="flex gap-1 rounded-lg border border-line bg-surface p-1 shadow-card" role="group" aria-label="Lọc trạng thái">
          {TABS.map(([v, label]) => (
            <button key={v} type="button" aria-pressed={tab === v} onClick={() => { setTab(v); setCurrentId(null); }}
              className={`h-9 rounded-md px-3 text-sm transition ${tab === v ? "bg-board font-medium text-chalk" : "text-muted hover:text-foreground"}`}>
              {label} <span className="tabular-nums opacity-70">{(items.data ?? []).filter((it) => v === "all" || it.status === v).length}</span>
            </button>
          ))}
        </div>} />
      <p className="text-xs text-muted">Phím tắt: ←→ ảnh · ↑↓ hàng · 1-9 tick checklist · A duyệt · R loại · U bỏ trạng thái · Enter so sánh lớn</p>

      {items.isPending ? <div className="h-64 animate-pulse rounded-lg bg-surface motion-reduce:animate-none" /> : !cur ? (
        <div className="rounded-lg border border-dashed border-line p-10 text-center">
          <p className="font-medium">{items.data?.length ? "Không có ảnh nào ở mục này" : "Chưa có ảnh final nào để duyệt"}</p>
          <p className="mt-1 text-sm text-muted">{items.data?.length ? "Chọn mục khác ở trên." : "Tạo ảnh Final trong trang sản phẩm, ảnh render xong sẽ hiện ở đây."}</p>
        </div>
      ) : (
        <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
          <div className="grid content-start gap-8">
            {groups.map((g) => (
              <section key={`${g[0].ownerId}|${g[0].scene}`} className="grid gap-3">
                <h2 className="font-medium">{g[0].title} <span className="text-sm font-normal text-muted">· {g[0].scene}</span></h2>
                <div className={`grid gap-3 ${g[0].kind === "product" ? "sm:grid-cols-[160px_1fr]" : ""}`}>
                  {g[0].kind === "product" && (
                    <figure className="grid content-start gap-1">
                      {g[0].sourceUrl ? <img src={g[0].sourceUrl} alt={`Ảnh gốc ${g[0].title}`} className="aspect-square w-full rounded-lg border border-line object-cover" />
                        : <div className="grid aspect-square place-items-center rounded-lg border border-dashed border-line text-xs text-muted">Không có ảnh gốc</div>}
                      <figcaption className="text-xs text-muted">Ảnh gốc</figcaption>
                    </figure>
                  )}
                  <div className={`grid gap-3 ${g[0].width > g[0].height * 1.5 ? "grid-cols-1 md:grid-cols-2" : "grid-cols-2 md:grid-cols-3"}`}>
                    {g.map((it) => (
                      <button key={it.generationId} type="button" onClick={() => setCurrentId(it.generationId)} aria-current={it === cur}
                        className={`grid gap-1 rounded-lg border bg-surface p-1 text-left ${it === cur ? "border-accent ring-2 ring-accent/30" : "border-line"}`}>
                        <div className="relative overflow-hidden rounded-md" style={{ aspectRatio: `${it.width} / ${it.height}` }}>
                          <img src={it.renderUrl} alt={`${it.title} ${it.scene} v${it.variant}`} loading="lazy" className={`h-full w-full object-contain ${it.status === "rejected" ? "opacity-40" : ""}`} />
                          {it.safeZone && <SafeZone z={it.safeZone} />}
                        </div>
                        <span className="flex justify-between px-1 pb-1 text-xs">
                          <span className="text-muted">v{it.variant}</span>
                          <span className={it.status === "approved" ? "font-semibold text-success" : it.status === "rejected" ? "text-danger" : "text-muted"}>{LABEL[it.status]}</span>
                        </span>
                      </button>
                    ))}
                  </div>
                </div>
              </section>
            ))}
          </div>

          <aside className="grid content-start gap-5 rounded-xl border border-line bg-surface p-5 shadow-card lg:sticky lg:top-8">
            <div>
              <h2 className="font-semibold">{cur.title}, {cur.scene} v{cur.variant}</h2>
              <p className="text-xs text-muted">{cur.model} · ${cur.costUsd.toFixed(3)}{cur.reviewer && ` · ${LABEL[cur.status]} bởi ${cur.reviewer}`}</p>
            </div>
            <fieldset disabled={!isAdmin} className="grid gap-1">
              <legend className="mb-2 text-sm font-medium">Checklist</legend>
              {checklist.map((c, i) => (
                <label key={c} className="flex cursor-pointer items-start gap-2 py-1 text-sm">
                  <input type="checkbox" className="mt-1 accent-[var(--accent)]" checked={checks.has(c)} onChange={() => toggle(c)} />
                  <span className="flex-1">{c}</span>
                  <kbd className="rounded border border-line px-1.5 text-xs text-muted">{i + 1}</kbd>
                </label>
              ))}
            </fieldset>
            {isAdmin && (
              <div className="grid gap-2">
                <div className="grid grid-cols-2 gap-2">
                  <Button disabled={!allTicked || busy} onClick={() => decide("approved")}>Duyệt (A)</Button>
                  <Button variant="secondary" disabled={busy} onClick={() => decide("rejected")}>Loại (R)</Button>
                </div>
                {!allTicked && <p className="text-xs text-muted">Tick đủ checklist mới duyệt được.</p>}
                {cur.status !== "pending" && <Button variant="secondary" disabled={busy} onClick={() => undo.mutate({ id: cur.generationId })}>Bỏ trạng thái (U)</Button>}
                <Alert>{errorMessage(review.error ?? undo.error)}</Alert>
              </div>
            )}
            {cur.alsoShownAt.length > 0 && (
              <div className="grid gap-2">
                <p className="text-sm font-medium">Xem thử khi site crop</p>
                <div className="grid grid-cols-2 gap-2">
                  {cur.alsoShownAt.map(([w, h]) => (
                    <figure key={`${w}:${h}`} className="grid gap-1">
                      <img src={cur.renderUrl} alt="" className="w-full rounded object-cover" style={{ aspectRatio: `${w} / ${h}` }} />
                      <figcaption className="text-xs text-muted">{w}:{h}</figcaption>
                    </figure>
                  ))}
                </div>
              </div>
            )}
            {cur.exportUrl && (
              <div className="grid gap-2 text-sm">
                <p className="font-medium">Ảnh xuất</p>
                <p className="break-all text-xs text-muted">{cur.exportUrl.split("/").pop()}</p>
                <div className="flex gap-3 text-xs">
                  <a href={cur.exportUrl} target="_blank" rel="noreferrer" className="hover:underline">Mở ảnh</a>
                  <button type="button" className="hover:underline" onClick={() => navigator.clipboard.writeText(cur.exportUrl)}>Copy link</button>
                </div>
              </div>
            )}
            <div className="flex gap-3 text-xs">
              <button type="button" className="text-muted hover:text-foreground" onClick={() => compare.current?.showModal()}>So sánh lớn (Enter)</button>
              <a href={cur.rawUrl} target="_blank" rel="noreferrer" className="text-muted hover:text-foreground">Ảnh AI gốc</a>
            </div>
            <details className="text-sm">
              <summary className="cursor-pointer font-medium">Prompt đã dùng</summary>
              <pre className="mt-2 max-h-60 overflow-auto whitespace-pre-wrap text-xs text-muted">{cur.prompt}</pre>
            </details>
          </aside>
        </div>
      )}

      <dialog ref={compare} className="w-[min(1400px,96vw)] rounded-lg border border-line bg-background p-4 text-foreground backdrop:bg-black/80" onClick={(e) => e.target === compare.current && compare.current.close()}>
        {cur && (
          <div className="grid gap-3 md:grid-cols-2">
            {cur.kind === "product" && cur.sourceFullUrl && <img src={cur.sourceFullUrl} alt="Ảnh gốc" className="max-h-[85dvh] w-full rounded object-contain" />}
            <img src={cur.renderUrl} alt="Ảnh đã render" className="max-h-[85dvh] w-full rounded object-contain" />
          </div>
        )}
      </dialog>
    </div>
  );
}

function SafeZone({ z }: { z: { x: number; y: number; w: number; h: number } }) {
  return (
    <span aria-hidden className="pointer-events-none absolute rounded-sm border border-dashed border-white/90 shadow-[0_0_0_9999px_rgb(10_20_31/0.35)]"
      style={{ left: `${z.x}%`, top: `${z.y}%`, width: `${z.w}%`, height: `${z.h}%` }} />
  );
}
