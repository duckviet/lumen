"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import {
  getGetTemplateByIdQueryKey, getListTemplateVersionsByIdQueryKey, getListTemplatesQueryKey, useGetMe, useGetTemplateById,
  useListBrandKits, useSaveTemplateById, useUpdateTemplateMeta,
} from "@/shared/api/generated/api";
import type { Layout, Template, TemplateVersion } from "@/shared/api/generated/model";
import { Alert, Badge, Button, Field, PageHeader, Select, TextArea, errorMessage } from "@/shared/ui/ui";
import { LayoutEditor } from "./layout-editor";
import { History, PreviewImages, PromptPreview, pretty, useSample } from "./side-panel";
import { StyleTab } from "./style-tab";

const TABS = [["style", "Phong cách"], ["scenes", "Góc chụp"], ["layouts", "Bố cục banner"], ["checklist", "Checklist"], ["advanced", "Nâng cao"]] as const;
type Tab = (typeof TABS)[number][0];
const lines = (s: string) => s.split("\n").map((l) => l.trim()).filter(Boolean);
const tagList = (s: string) => [...new Set(s.split(",").map((t) => t.trim()).filter(Boolean))];

export default function TemplateEditorPage() {
  const { id } = useParams<{ id: string }>();
  const t = useGetTemplateById(id);
  const me = useGetMe();
  if (t.isPending) return <div className="h-96 animate-pulse rounded-lg bg-surface motion-reduce:animate-none" aria-busy="true" />;
  if (t.isError) return <Alert>{errorMessage(t.error)}</Alert>;
  return <Editor key={`${t.data.version}:${t.data.name}:${t.data.brandKitId}:${t.data.tags.join()}`} t={t.data} canEdit={me.data?.role === "admin"} />;
}

function Editor({ t, canEdit }: { t: TemplateVersion; canEdit: boolean }) {
  const qc = useQueryClient();
  const [tab, setTab] = useState<Tab>("style");
  const [draft, setDraft] = useState<Template>(t.body);
  const [name, setName] = useState(t.name);
  const [tags, setTags] = useState(t.tags.join(", "));
  const [kitId, setKitId] = useState(t.brandKitId ?? "");
  const [note, setNote] = useState("");
  const [brand, setBrand] = useState(""); // the brand block the kit and style write, from the prompt preview
  const kits = useListBrandKits();
  const s = useSample(draft);

  const bodyDirty = useMemo(() => pretty(draft) !== pretty(t.body), [draft, t.body]);
  const metaDirty = name !== t.name || tagList(tags).join() !== t.tags.join() || (kitId || null) !== t.brandKitId;
  const refresh = () => {
    qc.invalidateQueries({ queryKey: getGetTemplateByIdQueryKey(t.id) });
    qc.invalidateQueries({ queryKey: getListTemplateVersionsByIdQueryKey(t.id) });
    qc.invalidateQueries({ queryKey: getListTemplatesQueryKey() });
  };
  const save = useSaveTemplateById();
  const meta = useUpdateTemplateMeta();
  const saving = save.isPending || meta.isPending;
  const canSave = name.trim() !== "" && (bodyDirty || metaDirty || t.version === 0);
  const submit = async () => {
    // Meta first: the body's brand block is written from the template's kit.
    if (metaDirty) await meta.mutateAsync({ id: t.id, data: { name: name.trim(), tags: tagList(tags), brandKitId: kitId || null, archived: t.archived } });
    if (bodyDirty || t.version === 0) await save.mutateAsync({ id: t.id, data: { body: draft, note: note || (t.version === 0 && !bodyDirty ? "Bản đầu tiên" : "") } });
    refresh();
  };
  const patch = (p: Partial<Template>) => setDraft({ ...draft, ...p });

  return (
    <div className="grid gap-8">
      <PageHeader title={t.name} back={<Link href="/templates" className="text-muted hover:text-foreground">← Template</Link>}
        description={<span className="flex flex-wrap items-center gap-2">
          {t.isDefault && <Badge tone="accent">Mặc định</Badge>}
          {t.archived && <Badge>Đã lưu trữ</Badge>}
          <span>{t.version ? `Version ${t.version}` : "Chưa lưu version nào"}.</span>
          {!canEdit && <span>Chỉ admin được sửa.</span>}
        </span>} />

      <div className="grid gap-8 xl:grid-cols-[minmax(0,1fr)_380px] xl:items-start">
        <div className="grid min-w-0 gap-8">
          <fieldset disabled={!canEdit} className="grid gap-4 rounded-xl border border-line bg-surface p-5 md:grid-cols-3 md:items-start">
            <Field label="Tên template" required value={name} onChange={(e) => setName(e.target.value)} />
            <Field label="Nhãn" value={tags} onChange={(e) => setTags(e.target.value)} placeholder="Ví dụ: Tết, đông lạnh" hint="Cách nhau bằng dấu phẩy, dùng để lọc" />
            <div className="grid gap-1.5">
              <Select label="Brand kit" value={kitId} onChange={(e) => setKitId(e.target.value)}>
                <option value="">Có sẵn (Trần Vàng)</option>
                {kits.data?.map((k) => <option key={k.id} value={k.id}>{k.name}</option>)}
              </Select>
              <p className="text-xs text-muted">Màu, font, logo trên banner. <Link href={kitId ? `/brand/${kitId}` : "/brand"} className="underline">{kitId ? "Sửa brand kit này" : "Brand kit"}</Link></p>
            </div>
          </fieldset>

          <div role="tablist" aria-label="Phần của template" className="flex gap-1 overflow-x-auto border-b border-line">
            {TABS.map(([k, label]) => (
              <button key={k} role="tab" type="button" aria-selected={tab === k} onClick={() => setTab(k)}
                className={`-mb-px shrink-0 border-b-2 px-4 py-2.5 text-sm font-medium ${tab === k ? "border-accent text-foreground" : "border-transparent text-muted hover:text-foreground"}`}>
                {label}
              </button>
            ))}
          </div>

          <div role="tabpanel" className="grid gap-6">
            {tab === "style" && (
              <StyleTab draft={draft} canEdit={canEdit} onChange={setDraft} onAnalyzed={(a) => {
                setDraft({ ...draft, style: a.style });
                if (/^Template mới/.test(name) && a.name) setName(a.name);
              }} />
            )}
            {tab === "scenes" && (
              <fieldset disabled={!canEdit} className="grid gap-4">
                <p className="max-w-[65ch] text-sm text-muted">Mỗi góc chụp là một kiểu ảnh sản phẩm. Tên dùng trong trang sản phẩm; prompt viết bằng tiếng Anh.</p>
                {draft.scenes.map((sc, i) => (
                  <div key={i} className="grid gap-3 rounded-xl border border-line bg-surface p-4 md:grid-cols-[180px_1fr_auto] md:items-start">
                    <Field label="Tên" value={sc.name} placeholder="Ví dụ: topdown"
                      onChange={(e) => patch({ scenes: draft.scenes.map((x, j) => (j === i ? { ...x, name: e.target.value } : x)) })} />
                    <TextArea label="Prompt" rows={3} value={sc.prompt}
                      onChange={(e) => patch({ scenes: draft.scenes.map((x, j) => (j === i ? { ...x, prompt: e.target.value } : x)) })} />
                    {canEdit && <Button type="button" variant="ghost" className="text-danger md:mt-7"
                      onClick={() => { if (confirm(`Xoá góc chụp "${sc.name || "chưa đặt tên"}"?`)) patch({ scenes: draft.scenes.filter((_, j) => j !== i) }); }}>Xoá</Button>}
                  </div>
                ))}
                {canEdit && <Button type="button" variant="secondary" className="justify-self-start" onClick={() => patch({ scenes: [...draft.scenes, { name: "", prompt: "" }] })}>Thêm góc chụp</Button>}
              </fieldset>
            )}
            {tab === "layouts" && (
              <fieldset disabled={!canEdit} className="grid gap-5">
                {draft.layouts.map((l, i) => (
                  <LayoutEditor key={i} layout={l} brandKitId={kitId || null} canEdit={canEdit}
                    onChange={(next: Layout) => patch({ layouts: draft.layouts.map((x, j) => (j === i ? next : x)) })}
                    onRemove={() => patch({ layouts: draft.layouts.filter((_, j) => j !== i) })} />
                ))}
                {canEdit && <Button type="button" variant="secondary" className="justify-self-start"
                  onClick={() => patch({ layouts: [...draft.layouts, { name: "", width: 1600, height: 900, overlay: true, prompt: "", textZone: { x: 6, y: 12, w: 42, h: 76 } }] })}>Thêm layout</Button>}
              </fieldset>
            )}
            {tab === "checklist" && (
              <fieldset disabled={!canEdit} className="grid gap-4 md:grid-cols-3">
                {(["product", "banner", "cover"] as const).map((k) => (
                  <TextArea key={k + draft.checklists[k].join("\n")} label={{ product: "Ảnh sản phẩm", banner: "Banner có chữ", cover: "Ảnh bìa bài viết" }[k]} rows={8}
                    defaultValue={draft.checklists[k].join("\n")} hint="Mỗi dòng một mục, hiện khi duyệt ảnh"
                    onBlur={(e) => patch({ checklists: { ...draft.checklists, [k]: lines(e.target.value) } })} />
                ))}
              </fieldset>
            )}
            {tab === "advanced" && <Advanced draft={draft} brand={brand} canEdit={canEdit} onChange={patch} />}
          </div>

          {canEdit && (
            <div className="sticky bottom-0 z-10 -mx-4 grid gap-3 border-t border-line bg-background/95 px-4 py-4 backdrop-blur md:grid-cols-[1fr_auto] md:items-end">
              <Field label="Ghi chú cho version mới" value={note} onChange={(e) => setNote(e.target.value)} placeholder="Ví dụ: ánh sáng ấm hơn" />
              <div className="flex items-center gap-3">
                <span className="text-sm text-muted">{bodyDirty || metaDirty ? "Có thay đổi chưa lưu" : t.version === 0 ? "Chưa lưu version nào" : "Đã lưu"}</span>
                <Button disabled={!canSave || saving} onClick={() => submit().catch(() => undefined)}>
                  {saving ? "Đang lưu…" : t.version === 0 && !bodyDirty ? "Lưu làm version 1" : bodyDirty ? "Lưu version mới" : "Lưu"}
                </Button>
              </div>
              <div className="md:col-span-2"><Alert>{errorMessage(meta.error ?? save.error)}</Alert></div>
            </div>
          )}
        </div>

        <aside className="grid content-start gap-8 xl:sticky xl:top-20 xl:max-h-[calc(100dvh-6rem)] xl:overflow-y-auto xl:pr-1">
          <PreviewImages id={t.id} draft={draft} s={s} canEdit={canEdit} coverUrl={t.coverUrl}
            onRestore={(b) => { setDraft(b); setNote("Theo ảnh minh hoạ"); }} />
          <PromptPreview id={t.id} draft={draft} s={s} onBrand={setBrand} />
          <History id={t.id} draft={draft} canEdit={canEdit} onRestore={(b, v) => { setDraft(b); setNote(`Khôi phục version ${v}`); }} />
        </aside>
      </div>
    </div>
  );
}

/** Brand block (written by the kit and style unless edited by hand), rules, negative and finish. */
function Advanced({ draft, brand, canEdit, onChange }: { draft: Template; brand: string; canEdit: boolean; onChange: (p: Partial<Template>) => void }) {
  const custom = !draft.style || !!draft.brandCustom;
  return (
    <fieldset disabled={!canEdit} className="grid gap-6">
      {custom ? (
        <div className="grid gap-2">
          <TextArea label="Phong cách thương hiệu (sửa tay)" rows={6} value={draft.brand} onChange={(e) => onChange({ brand: e.target.value })}
            hint="Màu, chất liệu nền, ánh sáng, cảm giác chung bằng tiếng Anh. Dùng cho mọi ảnh của template này." />
          {draft.style && canEdit && <Button type="button" variant="secondary" className="justify-self-start" onClick={() => onChange({ brandCustom: false })}>Khôi phục theo brand kit</Button>}
        </div>
      ) : (
        <div className="grid gap-2">
          <span className="text-sm font-medium">Phong cách thương hiệu <Badge>viết từ brand kit</Badge></span>
          <p className="rounded-lg border border-line bg-surface p-3 text-sm leading-relaxed">{brand || "Chọn sản phẩm mẫu ở cột bên để xem đoạn này."}</p>
          {canEdit && <Button type="button" variant="ghost" className="justify-self-start"
            onClick={() => onChange({ brandCustom: true, brand: brand || draft.brand })}>Sửa tay đoạn này</Button>}
        </div>
      )}
      <TextArea label="Không vẽ chữ" rows={2} value={draft.noText} onChange={(e) => onChange({ noText: e.target.value })} />
      <TextArea label="Quy tắc về người" rows={2} value={draft.people} onChange={(e) => onChange({ people: e.target.value })} hint="Áp dụng cho banner" />
      <TextArea label="Negative" rows={3} value={draft.negative} onChange={(e) => onChange({ negative: e.target.value })} hint="Những thứ không được xuất hiện, cách nhau bằng dấu phẩy. Negative của brand kit luôn được thêm vào." />
      <div className="grid max-w-md grid-cols-2 gap-4">
        <Field label="Grain" type="number" min={0} max={40} step={1} value={draft.finish.grain}
          onChange={(e) => onChange({ finish: { ...draft.finish, grain: Number(e.target.value) } })} hint="Hạt phim, 0 đến 40" />
        <Field label="Vignette" type="number" min={0} max={1} step={0.01} value={draft.finish.vignette}
          onChange={(e) => onChange({ finish: { ...draft.finish, vignette: Number(e.target.value) } })} hint="Tối góc, 0 đến 1" />
      </div>
    </fieldset>
  );
}
