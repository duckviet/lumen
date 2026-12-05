"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import {
  getGetTemplateQueryKey, getListTemplateVersionsQueryKey, useGetMe, useGetTemplate, useGetTemplateVersion,
  useListProducts, useListTemplateVersions, usePreviewPrompt, useSaveTemplate,
} from "@/shared/api/generated/api";
import type { Layout, Template } from "@/shared/api/generated/model";
import { diffLines } from "@/shared/lib/diff";
import {Alert, Button, Field, PageHeader, TextArea, errorMessage} from "@/shared/ui/ui";

const lines = (s: string) => s.split("\n").map((l) => l.trim()).filter(Boolean);
const pretty = (t: Template) => JSON.stringify(t, null, 2);

export default function TemplatesPage() {
  const current = useGetTemplate();
  const me = useGetMe();
  if (current.isPending) return <div className="h-96 animate-pulse rounded-lg bg-surface motion-reduce:animate-none" aria-busy="true" />;
  if (current.isError) return <Alert>{errorMessage(current.error)}</Alert>;
  return <Editor key={current.data.version} version={current.data.version} saved={current.data.body} canEdit={me.data?.role === "admin"} />;
}

function Editor({ version, saved, canEdit }: { version: number; saved: Template; canEdit: boolean }) {
  const qc = useQueryClient();
  const [draft, setDraft] = useState<Template>(saved);
  const [note, setNote] = useState("");
  const dirty = useMemo(() => pretty(draft) !== pretty(saved), [draft, saved]);
  const save = useSaveTemplate({
    mutation: {
      onSuccess: (v) => {
        qc.setQueryData(getGetTemplateQueryKey(), v);
        qc.invalidateQueries({ queryKey: getListTemplateVersionsQueryKey() });
      },
    },
  });
  const patch = (p: Partial<Template>) => setDraft({ ...draft, ...p });

  return (
    <div className="grid gap-8 lg:grid-cols-[minmax(0,1fr)_380px]">
      <div className="grid gap-10">
        <PageHeader title="Template" description={<>
          {version === 0 ? "Đang dùng template mặc định, chưa lưu version nào." : `Đang ở version ${version}.`}{" "}
          Prompt cuối ghép theo thứ tự: brand, scene, locks của sản phẩm, phụ kiện, không chữ, negative.
          {!canEdit && " Chỉ admin được sửa."}
        </>} />

        <fieldset disabled={!canEdit} className="grid gap-10">
          <Section title="Brand">
            <TextArea label="Phong cách thương hiệu" rows={5} value={draft.brand} onChange={(e) => patch({ brand: e.target.value })}
              hint="Màu, chất liệu nền, ánh sáng, cảm giác chung. Dùng cho mọi ảnh." />
            <TextArea label="Không vẽ chữ" rows={2} value={draft.noText} onChange={(e) => patch({ noText: e.target.value })} />
            <TextArea label="Quy tắc về người" rows={2} value={draft.people} onChange={(e) => patch({ people: e.target.value })} hint="Áp dụng cho banner" />
            <TextArea label="Negative" rows={3} value={draft.negative} onChange={(e) => patch({ negative: e.target.value })} hint="Những thứ không được xuất hiện, cách nhau bằng dấu phẩy" />
          </Section>

          <Section title="Hậu xử lý">
            <div className="grid max-w-md grid-cols-2 gap-4">
              <Field label="Grain" type="number" min={0} max={40} step={1} value={draft.finish.grain}
                onChange={(e) => patch({ finish: { ...draft.finish, grain: Number(e.target.value) } })} hint="0 đến 40" />
              <Field label="Vignette" type="number" min={0} max={1} step={0.01} value={draft.finish.vignette}
                onChange={(e) => patch({ finish: { ...draft.finish, vignette: Number(e.target.value) } })} hint="0 đến 1" />
            </div>
          </Section>

          <Section title="Scene (ảnh sản phẩm)" action={canEdit && <Button type="button" variant="secondary" onClick={() => patch({ scenes: [...draft.scenes, { name: "", prompt: "" }] })}>Thêm scene</Button>}>
            {draft.scenes.map((s, i) => (
              <div key={i} className="grid gap-3 rounded-lg border border-line bg-surface p-4 md:grid-cols-[180px_1fr_auto] md:items-start">
                <Field label="Tên" value={s.name} placeholder="Ví dụ: topdown"
                  onChange={(e) => patch({ scenes: draft.scenes.map((x, j) => (j === i ? { ...x, name: e.target.value } : x)) })} />
                <TextArea label="Prompt" rows={3} value={s.prompt}
                  onChange={(e) => patch({ scenes: draft.scenes.map((x, j) => (j === i ? { ...x, prompt: e.target.value } : x)) })} />
                {canEdit && <Button type="button" variant="danger" className="md:mt-7" onClick={() => patch({ scenes: draft.scenes.filter((_, j) => j !== i) })}>Xoá</Button>}
              </div>
            ))}
          </Section>

          <Section title="Layout (banner)" action={canEdit && <Button type="button" variant="secondary" onClick={() => patch({ layouts: [...draft.layouts, { name: "", width: 1600, height: 900, overlay: false, prompt: "" }] })}>Thêm layout</Button>}>
            {draft.layouts.map((l, i) => (
              <LayoutRow key={i} layout={l} canEdit={canEdit}
                onChange={(next) => patch({ layouts: draft.layouts.map((x, j) => (j === i ? next : x)) })}
                onRemove={() => patch({ layouts: draft.layouts.filter((_, j) => j !== i) })} />
            ))}
          </Section>

          <Section title="Checklist duyệt ảnh">
            <div className="grid gap-4 md:grid-cols-3">
              {(["product", "banner", "cover"] as const).map((k) => (
                <TextArea key={k + draft.checklists[k].join("\n")} label={{ product: "Ảnh sản phẩm", banner: "Banner có chữ", cover: "Ảnh bìa bài viết" }[k]} rows={7}
                  defaultValue={draft.checklists[k].join("\n")} hint="Mỗi dòng một mục"
                  onBlur={(e) => patch({ checklists: { ...draft.checklists, [k]: lines(e.target.value) } })} />
              ))}
            </div>
          </Section>
        </fieldset>

        {canEdit && (
          <div className="sticky bottom-0 -mx-4 grid gap-3 border-t border-line bg-background/95 px-4 py-4 backdrop-blur md:grid-cols-[1fr_auto] md:items-end">
            <Field label="Ghi chú cho version mới" value={note} onChange={(e) => setNote(e.target.value)} placeholder="Ví dụ: ánh sáng ấm hơn" />
            <div className="flex items-center gap-3">
              <span className="text-sm text-muted">{dirty ? "Có thay đổi chưa lưu" : version === 0 ? "Chưa lưu: đang dùng bản mặc định" : "Đã lưu"}</span>
              {/* The untouched default can be saved as v1, so later edits have a baseline to diff and restore. */}
              <Button disabled={(!dirty && version > 0) || save.isPending} onClick={() => save.mutate({ data: { body: draft, note: note || (version === 0 && !dirty ? "Template mặc định" : "") } })}>
                {version === 0 && !dirty ? "Lưu làm version 1" : "Lưu version mới"}
              </Button>
            </div>
            <div className="md:col-span-2"><Alert>{errorMessage(save.error)}</Alert></div>
          </div>
        )}
      </div>

      <aside className="grid content-start gap-8 lg:sticky lg:top-20 lg:max-h-[calc(100dvh-6rem)] lg:overflow-y-auto">
        <Preview draft={draft} />
        <History draft={draft} canEdit={canEdit} onRestore={(t, v) => { setDraft(t); setNote(`Khôi phục version ${v}`); }} />
      </aside>
    </div>
  );
}

function Section({ title, action, children }: { title: string; action?: React.ReactNode; children: React.ReactNode }) {
  return (
    <section className="grid gap-4">
      <div className="flex items-center justify-between gap-4">
        <h2 className="text-lg font-semibold">{title}</h2>
        {action}
      </div>
      {children}
    </section>
  );
}

function LayoutRow({ layout: l, canEdit, onChange, onRemove }: { layout: Layout; canEdit: boolean; onChange: (l: Layout) => void; onRemove: () => void }) {
  const zone = l.textZone ?? { x: 5, y: 10, w: 45, h: 80 };
  const crops = (l.alsoShownAt ?? []).map((r) => r.join(":")).join(", ");
  const num = (v: string) => Number(v) || 0;
  return (
    <div className="grid gap-4 rounded-lg border border-line bg-surface p-4">
      <div className="grid gap-4 sm:grid-cols-2 md:grid-cols-4 md:items-start">
        <Field label="Tên" value={l.name} placeholder="Ví dụ: hero_main" onChange={(e) => onChange({ ...l, name: e.target.value })} />
        <Field label="Rộng (px)" type="number" value={l.width} onChange={(e) => onChange({ ...l, width: num(e.target.value) })} />
        <Field label="Cao (px)" type="number" value={l.height} onChange={(e) => onChange({ ...l, height: num(e.target.value) })} />
        <Field key={crops} label="Cũng bị crop thành" defaultValue={crops} placeholder="Ví dụ: 21:9, 1:1" hint="Tỉ lệ khác mà site hiển thị"
          onBlur={(e) => onChange({ ...l, alsoShownAt: e.target.value.split(",").map((r) => r.split(":").map(Number)).filter((r) => r.length === 2 && r[0] > 0 && r[1] > 0) })} />
      </div>
      <label className="flex items-center gap-2 text-sm">
        <input type="checkbox" checked={l.overlay} className="accent-[var(--accent)]"
          onChange={(e) => onChange({ ...l, overlay: e.target.checked, textZone: e.target.checked ? zone : undefined })} />
        Có chữ và logo đè lên ảnh
      </label>
      {l.overlay && (
        <div className="grid grid-cols-2 gap-4 md:grid-cols-4">
          {(["x", "y", "w", "h"] as const).map((k) => (
            <Field key={k} label={{ x: "Vùng chữ: trái (%)", y: "Trên (%)", w: "Rộng (%)", h: "Cao (%)" }[k]} type="number" min={0} max={100} value={zone[k]}
              onChange={(e) => onChange({ ...l, textZone: { ...zone, [k]: num(e.target.value) } })} />
          ))}
        </div>
      )}
      <TextArea label="Prompt" rows={3} value={l.prompt} onChange={(e) => onChange({ ...l, prompt: e.target.value })} />
      {canEdit && <Button type="button" variant="danger" className="justify-self-start" onClick={onRemove}>Xoá layout</Button>}
    </div>
  );
}

function Preview({ draft }: { draft: Template }) {
  const products = useListProducts();
  const [productId, setProductId] = useState("");
  const [scene, setScene] = useState("");
  const preview = usePreviewPrompt();
  const pid = productId || products.data?.[0]?.id || "";
  const sc = draft.scenes.some((s) => s.name === scene) ? scene : draft.scenes[0]?.name ?? "";
  const key = JSON.stringify([draft, pid, sc]);

  useEffect(() => {
    if (!pid || !sc) return;
    const t = setTimeout(() => preview.mutate({ data: { body: draft, productId: pid, scene: sc } }), 400);
    return () => clearTimeout(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- key captures draft, product and scene
  }, [key]);

  return (
    <section className="grid gap-3">
      <h2 className="text-lg font-semibold">Xem trước prompt</h2>
      {products.data?.length === 0 ? <p className="text-sm text-muted">Thêm một sản phẩm để xem prompt cuối.</p> : (
        <div className="grid grid-cols-2 gap-3">
          <select aria-label="Sản phẩm" className="h-10 rounded-lg border border-line bg-surface px-2 text-sm" value={pid} onChange={(e) => setProductId(e.target.value)}>
            {products.data?.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
          </select>
          <select aria-label="Scene" className="h-10 rounded-lg border border-line bg-surface px-2 text-sm" value={sc} onChange={(e) => setScene(e.target.value)}>
            {draft.scenes.map((s) => <option key={s.name} value={s.name}>{s.name || "(chưa đặt tên)"}</option>)}
          </select>
        </div>
      )}
      <Alert>{errorMessage(preview.error)}</Alert>
      {preview.data && (
        <pre className={`max-h-96 overflow-auto whitespace-pre-wrap rounded-lg border border-line bg-surface p-3 text-xs leading-relaxed ${preview.isPending ? "opacity-60" : ""}`}>{preview.data.prompt}</pre>
      )}
    </section>
  );
}

function History({ draft, canEdit, onRestore }: { draft: Template; canEdit: boolean; onRestore: (t: Template, v: number) => void }) {
  const versions = useListTemplateVersions();
  const [selected, setSelected] = useState(0);
  const version = useGetTemplateVersion(selected, { query: { enabled: selected > 0 } });
  const diff = useMemo(() => (version.data ? diffLines(pretty(draft), pretty(version.data.body)).filter((l) => l.kind !== "same") : []), [version.data, draft]);

  return (
    <section className="grid gap-3">
      <h2 className="text-lg font-semibold">Lịch sử version</h2>
      {versions.data?.length === 0 && <p className="text-sm text-muted">Chưa lưu version nào.</p>}
      <ol className="grid gap-1">
        {versions.data?.map((v) => (
          <li key={v.version}>
            <button type="button" onClick={() => setSelected(selected === v.version ? 0 : v.version)} aria-expanded={selected === v.version}
              className={`w-full rounded-lg px-3 py-2 text-left text-sm ${selected === v.version ? "bg-surface" : "hover:bg-surface"}`}>
              <span className="font-medium">v{v.version}</span> {v.note || <span className="text-muted">(không ghi chú)</span>}
              <span className="block text-xs text-muted">{v.author || "?"} · {new Date(v.createdAt).toLocaleString("vi-VN")}</span>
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
    </section>
  );
}
