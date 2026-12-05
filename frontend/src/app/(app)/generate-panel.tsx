"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import {
  getListBannerGenerationsQueryKey, getListGenerationsQueryKey, useEstimateBannerGeneration, useEstimateGeneration, useGenerate,
  useGenerateBanner, useListBannerGenerations, useListGenerations, useRenderBanner, useRenderProduct,
} from "@/shared/api/generated/api";
import type { Generation, GenerationInputs, Quality } from "@/shared/api/generated/model";
import { Alert, Button, errorMessage } from "@/shared/ui/ui";
import { GenerationDialog } from "./generation-dialog";

const usd = (n: number) => `$${n.toFixed(n < 1 ? 3 : 2)}`;

type Kind = "product" | "banner";

/** Both owner kinds' hooks are called; the kind only picks which one is live (hooks cannot be conditional). */
function useGenerationApi(kind: Kind, id: string, poll = false) {
  const refetchInterval = (q: { state: { data?: Generation[] } }) =>
    poll && q.state.data?.some((g) => g.status === "queued" || g.status === "running") ? 2000 : false;
  const productList = useListGenerations(id, { query: { enabled: kind === "product", refetchInterval } });
  const bannerList = useListBannerGenerations(id, { query: { enabled: kind === "banner", refetchInterval } });
  return {
    list: kind === "product" ? productList : bannerList,
    listKey: kind === "product" ? getListGenerationsQueryKey(id) : getListBannerGenerationsQueryKey(id),
  };
}

/**
 * Generate images for a product (choose scenes) or a banner (its layout). `aspect` is the delivered
 * ratio for tiles; `inputsKey` changes when source photos or references change, to re-estimate.
 * `current` is the saved form, compared with each image's form; `onApply` copies an image's form back.
 */
export function GeneratePanel({ kind, id, scenes: allScenes = [], defaultVariants, aspect = [1, 1], inputsKey, blocked, current, onApply }: {
  kind: Kind; id: string; scenes?: string[]; defaultVariants: number; aspect?: [number, number]; inputsKey: string; blocked?: string;
  current: GenerationInputs; onApply?: (inputs: GenerationInputs) => void;
}) {
  const qc = useQueryClient();
  const [quality, setQuality] = useState<Quality>("draft");
  const [variants, setVariants] = useState(defaultVariants);
  const [scenes, setScenes] = useState<string[]>(allScenes);
  const productEstimate = useEstimateGeneration();
  const bannerEstimate = useEstimateBannerGeneration();
  const estimate = kind === "product" ? productEstimate : bannerEstimate;
  const { list: gens, listKey } = useGenerationApi(kind, id);
  const onQueued = { mutation: { onSuccess: () => { qc.invalidateQueries({ queryKey: listKey }); refreshEstimate(); } } };
  const productGenerate = useGenerate(onQueued);
  const bannerGenerate = useGenerateBanner(onQueued);
  const generate = kind === "product" ? productGenerate : bannerGenerate;
  const request = { quality, variants, ...(kind === "product" ? { scenes } : {}) };
  const ready = !blocked && (kind === "banner" || scenes.length > 0);
  // Re-estimate when queued images finish: spend switches from estimates to real cost.
  const pending = gens.data?.filter((g) => g.status === "queued" || g.status === "running").length ?? 0;
  const refreshEstimate = () => ready && estimate.mutate({ id, data: request });

  useEffect(() => {
    if (!ready) return;
    const t = setTimeout(refreshEstimate, 250);
    return () => clearTimeout(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- re-estimate when the request or the inputs change
  }, [quality, variants, scenes.join(","), inputsKey, pending, ready]);

  const est = estimate.data;
  const overBudget = est ? est.monthSpentUsd + est.estimateUsd > est.budgetUsd : false;

  return (
    <section className="@container grid gap-6">
      <div>
        <h2 className="text-lg font-semibold tracking-tight">Tạo ảnh</h2>
        <p className="mt-1 max-w-[70ch] text-sm text-muted">
          Nháp (chất lượng thấp, rẻ) để chỉnh prompt{kind === "product" ? " và locks" : ""}. Khi ưng mới chạy Final; chỉ ảnh Final được duyệt. Ảnh đã tạo với cùng prompt sẽ không bị tính tiền lại.
          {kind === "banner" && " Chữ trên banner không nằm trong prompt: sửa chữ chỉ cần render lại, không tốn tiền."}
        </p>
      </div>
      {blocked ? <Alert>{blocked}</Alert> : (
        <div className="grid gap-4 rounded-xl border border-line bg-surface p-5 shadow-card @lg:grid-cols-2 @lg:items-end @3xl:grid-cols-[auto_auto_1fr_auto]">
          <fieldset>
            <legend className="mb-1.5 text-sm font-medium">Chất lượng</legend>
            <div className="inline-flex rounded-lg border border-line p-0.5">
              {(["draft", "final"] as const).map((q) => (
                <button key={q} type="button" aria-pressed={quality === q} onClick={() => setQuality(q)}
                  className={`h-9 rounded-md px-4 text-sm font-medium ${quality === q ? "bg-accent text-accent-ink" : "text-muted hover:text-foreground"}`}>
                  {q === "draft" ? "Nháp" : "Final"}
                </button>
              ))}
            </div>
          </fieldset>
          <label className="grid gap-1.5 text-sm font-medium">
            {kind === "product" ? "Biến thể mỗi scene" : "Số biến thể"}
            <select className="h-10 rounded-lg border border-line bg-background px-3" value={variants} onChange={(e) => setVariants(Number(e.target.value))}>
              {[1, 2, 3, 4].map((n) => <option key={n} value={n}>{n}</option>)}
            </select>
          </label>
          {kind === "banner" ? <span className="hidden @3xl:block" /> : <fieldset className="@lg:col-span-2 @3xl:col-span-1">
            <legend className="mb-1.5 text-sm font-medium">Scene</legend>
            <div className="flex flex-wrap gap-2">
              {allScenes.map((s) => (
                <label key={s} className="flex h-10 cursor-pointer items-center gap-2 rounded-lg border border-line px-3 text-sm">
                  <input type="checkbox" className="accent-[var(--accent)]" checked={scenes.includes(s)}
                    onChange={() => setScenes(scenes.includes(s) ? scenes.filter((x) => x !== s) : [...scenes, s])} />
                  {s}
                </label>
              ))}
            </div>
          </fieldset>}
          <Button className="@lg:col-span-2 @lg:justify-self-end @3xl:col-span-1" disabled={!est || est.queued === 0 || overBudget || generate.isPending || !ready}
            onClick={() => generate.mutate({ id, data: request })}>
            {generate.isPending ? "Đang xếp hàng…" : est && est.queued > 0 ? `Tạo ${est.queued} ảnh` : "Không có ảnh mới"}
          </Button>
          <p className="text-sm text-muted @lg:col-span-2 @3xl:col-span-4" aria-live="polite">
            {estimate.isPending && !est ? "Đang ước tính…" : est && <>
              <span className="font-medium text-foreground">{est.queued} ảnh mới</span>, {est.cached} ảnh đã có. Ước tính {usd(est.estimateUsd)} với {est.model}.
              {" "}Tháng này đã dùng {usd(est.monthSpentUsd)} trên trần {usd(est.budgetUsd)}.
              {overBudget && <span className="text-danger"> Vượt trần: giảm số ảnh hoặc nhờ admin tăng trần.</span>}
            </>}
          </p>
          <div className="@lg:col-span-2 @3xl:col-span-4"><Alert>{errorMessage(generate.error ?? estimate.error)}</Alert></div>
        </div>
      )}
      <Gallery kind={kind} id={id} aspect={aspect} current={current} onApply={onApply} />
    </section>
  );
}

function Gallery({ kind, id, aspect, current, onApply }: {
  kind: Kind; id: string; aspect: [number, number]; current: GenerationInputs; onApply?: (inputs: GenerationInputs) => void;
}) {
  const qc = useQueryClient();
  const [open, setOpen] = useState<string>();
  const { list, listKey } = useGenerationApi(kind, id, true);
  const onRendered = { mutation: { onSuccess: () => qc.invalidateQueries({ queryKey: listKey }) } };
  const productRender = useRenderProduct(onRendered);
  const bannerRender = useRenderBanner(onRendered);
  const rerender = kind === "product" ? productRender : bannerRender;
  const needsRender = list.data?.filter((g) => g.status === "done" && (g.renderStale || !g.renderUrl)).length ?? 0;
  if (list.isError) return <Alert>{errorMessage(list.error)}</Alert>;
  if (!list.data?.length) return list.isPending ? <div className="h-40 animate-pulse rounded-lg bg-surface motion-reduce:animate-none" /> : null;

  const selected = list.data.find((g) => g.id === open && g.status === "done");
  const groups = new Map<string, Generation[]>();
  for (const g of list.data) {
    const k = `${g.scene} · ${g.quality === "final" ? "Final" : "Nháp"}`;
    groups.set(k, [...(groups.get(k) ?? []), g]);
  }
  return (
    <div className="grid gap-8">
      {needsRender > 0 && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-line bg-surface p-4 text-sm">
          <p>{needsRender} ảnh chưa render theo template{kind === "banner" ? ", layout hoặc chữ" : ""} hiện tại. Render lại không tốn tiền.</p>
          <Button variant="secondary" disabled={rerender.isPending} onClick={() => rerender.mutate({ id })}>
            {rerender.isPending ? "Đang render…" : "Render lại"}
          </Button>
          <div className="w-full"><Alert>{errorMessage(rerender.error)}</Alert></div>
        </div>
      )}
      {[...groups].map(([title, gens]) => (
        <div key={title} className="grid gap-3">
          <div className="flex flex-wrap items-baseline justify-between gap-2">
            <h3 className="font-medium">{title}</h3>
            <details className="text-sm">
              <summary className="cursor-pointer text-muted hover:text-foreground">Prompt mới nhất</summary>
              <pre className="mt-2 max-w-3xl whitespace-pre-wrap rounded-lg border border-line bg-surface p-3 text-xs leading-relaxed">{gens[0].prompt}</pre>
            </details>
          </div>
          <div className={`grid gap-4 ${aspect[0] > aspect[1] * 1.5 ? "@2xl:grid-cols-2" : "grid-cols-2 @xl:grid-cols-3 @5xl:grid-cols-4"}`}>
            {gens.map((g) => <Tile key={g.id} g={g} aspect={aspect} onOpen={() => setOpen(g.id)} />)}
          </div>
        </div>
      ))}
      {selected && <GenerationDialog key={selected.id} g={selected} kind={kind} current={current} onApply={onApply} onClose={() => setOpen(undefined)} />}
    </div>
  );
}

function Tile({ g, aspect, onOpen }: { g: Generation; aspect: [number, number]; onOpen: () => void }) {
  const label = `v${g.variant}`;
  return (
    <figure className="grid gap-2">
      <div className="relative overflow-hidden rounded-xl border border-line bg-surface-2 shadow-card" style={{ aspectRatio: `${aspect[0]} / ${aspect[1]}` }}>
        {g.status === "done" ? (
          <button type="button" onClick={onOpen} aria-label={`Xem chi tiết ${g.scene} ${label}`} className="block h-full w-full cursor-zoom-in">
            <img src={g.renderUrl || g.url} alt={`${g.scene} ${label}`} loading="lazy" className="h-full w-full object-cover" />
          </button>
        ) : g.status === "failed" ? (
          <p className="grid h-full place-items-center p-4 text-center text-sm text-danger">{g.error || "Lỗi"}<span className="mt-1 block text-xs text-muted">Bấm Tạo lại để thử lại</span></p>
        ) : (
          <div className="grid h-full animate-pulse place-items-center text-sm text-muted motion-reduce:animate-none">{g.status === "running" ? "Đang tạo…" : "Đang chờ…"}</div>
        )}
      </div>
      <figcaption className="grid gap-1 text-xs text-muted">
        <span className="flex justify-between gap-2">
          <span>{label} · {new Date(g.createdAt).toLocaleString("vi-VN", { dateStyle: "short", timeStyle: "short" })}</span>
          {g.status === "done" && <span>{usd(g.costUsd)}</span>}
        </span>
        {g.status === "done" && (
          <span className="flex gap-3">
            <a href={g.url} target="_blank" rel="noreferrer" className="hover:text-foreground">Ảnh AI gốc</a>
            {g.renderError && <span className="text-danger" title={g.renderError}>Lỗi render</span>}
            {!g.renderError && g.renderStale && <span>Render cũ</span>}
          </span>
        )}
      </figcaption>
    </figure>
  );
}
