"use client";

import Link from "next/link";
import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { PlusIcon } from "@phosphor-icons/react";
import {
  getGetBrandKitQueryKey, getListBrandKitVersionsQueryKey, getListBrandKitsQueryKey, useCreateBrandKit, useGetBrandKit, useGetBrandKitVersion,
  useGetDefaultBrandKit, useGetMe, useGetStyleOptions, useListBrandKitVersions, useListBrandKits, useOverlaySample, useRenameBrandKit,
  useSaveBrandKit, useUploadBrandAsset,
} from "@/shared/api/generated/api";
import type { BrandKit, BrandKitVersion } from "@/shared/api/generated/model";
import { Alert, Badge, Button, Field, PageHeader, TextArea, errorMessage } from "@/shared/ui/ui";

const SAMPLE_LAYOUT = { name: "mau", width: 1600, height: 900, overlay: true, prompt: "", textZone: { x: 6, y: 12, w: 46, h: 76 } };
const COLORS = [["primary", "Nền mờ sau chữ"], ["accentLight", "Tagline và tiêu đề"], ["text", "Dòng phụ và ghi chú"], ["accent", "Màu logo"]] as const;
const FONTS = [["heading", "Tiêu đề"], ["body", "Chữ thường"], ["bodyBold", "Chữ đậm (dòng phụ)"], ["script", "Chữ viết tay (tagline)"]] as const;
const HEX = /^#[0-9a-fA-F]{6}$/;

export default function BrandPage() {
  const qc = useQueryClient();
  const kits = useListBrandKits();
  const me = useGetMe();
  const canEdit = me.data?.role === "admin";
  const [selected, setSelected] = useState("");
  const id = selected || kits.data?.[0]?.id || "";
  const create = useCreateBrandKit({ mutation: { onSuccess: (k) => { qc.invalidateQueries({ queryKey: getListBrandKitsQueryKey() }); setSelected(k.id); } } });

  return (
    <div className="grid gap-8">
      <PageHeader title="Brand kit" back={<Link href="/templates" className="text-muted hover:text-foreground">← Template</Link>}
        description="Màu, font, logo và nút vẽ trên banner, cùng phần phong cách chung gửi cho AI. Mỗi template chọn một brand kit; template không chọn dùng bộ có sẵn."
        actions={canEdit && <Button disabled={create.isPending} onClick={() => create.mutate({ data: { name: `Brand kit ${(kits.data?.length ?? 0) + 1}`, ...(id ? { fromId: id } : {}) } })}>
          <PlusIcon size={16} weight="bold" />{id ? "Nhân bản bộ đang xem" : "Tạo brand kit"}
        </Button>} />
      <Alert>{errorMessage(kits.error ?? create.error)}</Alert>
      <div className="flex flex-wrap gap-2" role="tablist" aria-label="Brand kit">
        {kits.data?.map((k) => (
          <button key={k.id} role="tab" type="button" aria-selected={id === k.id} onClick={() => setSelected(k.id)}
            className={`h-9 rounded-full border px-4 text-sm ${id === k.id ? "border-accent bg-accent-soft font-medium text-accent-strong" : "border-line hover:bg-surface"}`}>
            {k.name}<span className="ml-1.5 text-muted">{k.templates} template</span>
          </button>
        ))}
      </div>
      {kits.data?.length === 0 && <DefaultKit canEdit={canEdit} onCreate={() => create.mutate({ data: { name: "Brand kit chính" } })} />}
      {id && <KitLoader key={id} id={id} canEdit={canEdit} />}
    </div>
  );
}

function DefaultKit({ canEdit, onCreate }: { canEdit: boolean; onCreate: () => void }) {
  const def = useGetDefaultBrandKit();
  return (
    <div className="grid gap-4 rounded-xl border border-dashed border-line p-6">
      <p className="max-w-[65ch] text-sm">Đang dùng bộ có sẵn (navy và vàng, font Trần Vàng). Tạo brand kit để đổi màu, font, logo; bản tạo ra bắt đầu từ bộ có sẵn.</p>
      {def.data && <Sample kit={def.data.body} />}
      {canEdit && <Button className="justify-self-start" onClick={onCreate}>Tạo brand kit từ bộ có sẵn</Button>}
    </div>
  );
}

function KitLoader({ id, canEdit }: { id: string; canEdit: boolean }) {
  const kit = useGetBrandKit(id);
  if (kit.isPending) return <div className="h-96 animate-pulse rounded-xl bg-surface motion-reduce:animate-none" aria-busy="true" />;
  if (kit.isError) return <Alert>{errorMessage(kit.error)}</Alert>;
  return <KitEditor key={`${kit.data.version}:${kit.data.name}`} k={kit.data} canEdit={canEdit} />;
}

function KitEditor({ k, canEdit }: { k: BrandKitVersion; canEdit: boolean }) {
  const qc = useQueryClient();
  const [draft, setDraft] = useState<BrandKit>(k.body);
  const [name, setName] = useState(k.name);
  const [note, setNote] = useState("");
  const [assets, setAssets] = useState<Record<string, { url: string; name: string }>>(
    Object.fromEntries(Object.entries(k.assets).map(([key, url]) => [key, { url, name: key.split("/").pop() ?? key }])));
  const catalog = useGetStyleOptions();
  const dirty = JSON.stringify(draft) !== JSON.stringify(k.body);
  const refresh = () => {
    qc.invalidateQueries({ queryKey: getGetBrandKitQueryKey(k.id) });
    qc.invalidateQueries({ queryKey: getListBrandKitVersionsQueryKey(k.id) });
    qc.invalidateQueries({ queryKey: getListBrandKitsQueryKey() });
  };
  const save = useSaveBrandKit({ mutation: { onSuccess: refresh } });
  const rename = useRenameBrandKit({ mutation: { onSuccess: refresh } });
  const upload = useUploadBrandAsset({ mutation: { onSuccess: (a) => setAssets((m) => ({ ...m, [a.key]: { url: a.url, name: a.name } })) } });
  const set = <K extends keyof BrandKit>(key: K, v: Partial<BrandKit[K]>) => setDraft({ ...draft, [key]: { ...(draft[key] as object), ...v } });
  const badHex = [...Object.values(draft.colors), draft.button.fill, draft.button.text].some((c) => !HEX.test(c));
  const fontOptions = [...(catalog.data?.fonts ?? []), ...Object.keys(assets).filter((x) => /\.(ttf|otf)$/i.test(x))];
  const uploadFile = (kind: "logo" | "font", then: (key: string) => void) => (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (file) upload.mutate({ data: { kind, file } }, { onSuccess: (a) => then(a.key) });
  };
  const fontLabel = (f: string) => assets[f]?.name ?? f;

  return (
    <div className="grid gap-8 xl:grid-cols-[minmax(0,1fr)_420px] xl:items-start">
      <fieldset disabled={!canEdit} className="grid min-w-0 gap-8">
        <div className="flex flex-wrap items-end gap-3">
          <Field label="Tên brand kit" value={name} onChange={(e) => setName(e.target.value)} />
          {name.trim() && name !== k.name && <Button variant="secondary" disabled={rename.isPending} onClick={() => rename.mutate({ id: k.id, data: { name: name.trim() } })}>Đổi tên</Button>}
        </div>

        <section className="grid gap-4">
          <h2 className="text-lg font-semibold tracking-tight">Màu</h2>
          <div className="grid gap-4 sm:grid-cols-2">
            {COLORS.map(([key, label]) => <Color key={key} label={label} value={draft.colors[key]} onChange={(v) => set("colors", { [key]: v })} />)}
          </div>
          <p className="text-sm text-muted">Màu chữ, nút và logo vẽ đúng mã màu. Màu trong ảnh AI chỉ gần đúng vì đi qua prompt.</p>
        </section>

        <section className="grid gap-4">
          <h2 className="text-lg font-semibold tracking-tight">Logo</h2>
          <div className="grid gap-4 sm:grid-cols-2">
            {(["light", "dark"] as const).map((v) => (
              <div key={v} className="grid gap-2 rounded-xl border border-line bg-surface p-4">
                <span className="text-sm font-medium">{v === "light" ? "Bản sáng (đặt trên nền tối)" : "Bản tối (đặt trên nền sáng)"}</span>
                <div className={`grid h-20 place-items-center rounded-lg ${v === "light" ? "bg-[#0e243d]" : "bg-[#f4efe6]"}`}>
                  {draft.logo[v] && assets[draft.logo[v]]
                    ? <img src={assets[draft.logo[v]].url} alt={`Logo ${v === "light" ? "sáng" : "tối"}`} className="max-h-14 max-w-[80%] object-contain" />
                    : <span className={`text-sm ${v === "light" ? "text-white/70" : "text-black/60"}`}>{draft.logo[v] ? "Logo đã tải lên" : "Logo có sẵn"}</span>}
                </div>
                {canEdit && (
                  <div className="flex flex-wrap items-center gap-2">
                    <label className="inline-flex h-9 cursor-pointer items-center rounded-lg border border-line px-3 text-sm hover:bg-background">
                      Tải PNG lên<input type="file" accept="image/png" className="sr-only" onChange={uploadFile("logo", (key) => set("logo", { [v]: key }))} />
                    </label>
                    {draft.logo[v] && <Button type="button" variant="ghost" onClick={() => set("logo", { [v]: "" })}>Dùng logo có sẵn</Button>}
                  </div>
                )}
              </div>
            ))}
          </div>
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" className="accent-[var(--accent)]" checked={draft.logo.tint} onChange={(e) => set("logo", { tint: e.target.checked })} />
            Tô logo bằng màu logo ở trên (bỏ chọn để giữ màu gốc của file PNG)
          </label>
        </section>

        <section className="grid gap-4">
          <h2 className="text-lg font-semibold tracking-tight">Font</h2>
          <div className="grid gap-4 sm:grid-cols-2">
            {FONTS.map(([key, label]) => (
              <label key={key} className="grid gap-1.5 text-sm">
                <span className="font-medium">{label}</span>
                <select className="h-10 rounded-lg border border-line bg-surface px-2" value={draft.fonts[key]} onChange={(e) => set("fonts", { [key]: e.target.value })}>
                  {!fontOptions.includes(draft.fonts[key]) && <option value={draft.fonts[key]}>{fontLabel(draft.fonts[key])}</option>}
                  {fontOptions.map((f) => <option key={f} value={f}>{fontLabel(f)}</option>)}
                </select>
              </label>
            ))}
          </div>
          {canEdit && (
            <label className="inline-flex h-9 w-fit cursor-pointer items-center rounded-lg border border-line px-3 text-sm hover:bg-surface">
              Tải font lên (TTF hoặc OTF, đủ dấu tiếng Việt)<input type="file" accept=".ttf,.otf,font/ttf,font/otf" className="sr-only" onChange={uploadFile("font", () => undefined)} />
            </label>
          )}
        </section>

        <section className="grid gap-4">
          <h2 className="text-lg font-semibold tracking-tight">Nút</h2>
          <div className="grid gap-4 sm:grid-cols-2">
            <Color label="Màu nút" value={draft.button.fill} onChange={(v) => set("button", { fill: v })} />
            <Color label="Chữ trên nút" value={draft.button.text} onChange={(v) => set("button", { text: v })} />
          </div>
          <label className="grid max-w-md gap-1.5 text-sm">
            <span className="flex justify-between"><span className="font-medium">Bo góc</span><span className="text-muted">{draft.button.radius === 0 ? "Vuông" : draft.button.radius === 1 ? "Tròn hẳn" : `${Math.round(draft.button.radius * 100)}%`}</span></span>
            <input type="range" min={0} max={1} step={0.05} value={draft.button.radius} className="accent-[var(--accent)]" onChange={(e) => set("button", { radius: Number(e.target.value) })} />
          </label>
        </section>

        <section className="grid gap-4">
          <h2 className="text-lg font-semibold tracking-tight">Gửi cho AI</h2>
          <TextArea label="Phong cách chung" rows={4} value={draft.prompt} onChange={(e) => setDraft({ ...draft, prompt: e.target.value })}
            hint="Tiếng Anh. Đứng đầu đoạn phong cách của mọi template dùng bộ này, trước setting nền và ánh sáng." />
          <TextArea label="Negative" rows={2} value={draft.negative} onChange={(e) => setDraft({ ...draft, negative: e.target.value })}
            hint="Luôn thêm vào negative của mọi template dùng bộ này." />
        </section>

        {canEdit && (
          <div className="sticky bottom-0 z-10 -mx-4 grid gap-3 border-t border-line bg-background/95 px-4 py-4 backdrop-blur md:grid-cols-[1fr_auto] md:items-end">
            {k.templates.length > 0 && dirty && (
              <p className="text-sm md:col-span-2">Lưu sẽ đổi banner render sau này của: <span className="font-medium">{k.templates.map((t) => t.name).join(", ")}</span>. Ảnh đã tạo và đã duyệt giữ nguyên.</p>
            )}
            <Field label="Ghi chú cho version mới" value={note} onChange={(e) => setNote(e.target.value)} placeholder="Ví dụ: đổi màu vàng đậm hơn" />
            <Button disabled={!dirty || badHex || save.isPending} onClick={() => save.mutate({ id: k.id, data: { body: draft, note } })}>
              {save.isPending ? "Đang lưu…" : "Lưu version mới"}
            </Button>
            {badHex && <p className="text-sm text-danger md:col-span-2">Mã màu phải có dạng #RRGGBB.</p>}
            <div className="md:col-span-2"><Alert>{errorMessage(save.error ?? rename.error ?? upload.error)}</Alert></div>
          </div>
        )}
      </fieldset>

      <aside className="grid content-start gap-6 xl:sticky xl:top-20">
        <div className="grid gap-2">
          <h2 className="text-lg font-semibold tracking-tight">Xem trước trên banner</h2>
          <Sample kit={badHex ? k.body : draft} />
          <p className="text-xs text-muted">Chữ mẫu vẽ trên nền xám bằng đúng font, màu, logo và nút của bộ đang sửa. Không tốn tiền.</p>
        </div>
        {k.templates.length > 0 && (
          <div className="grid gap-2 text-sm">
            <span className="font-medium">Template dùng bộ này</span>
            <div className="flex flex-wrap gap-1.5">{k.templates.map((t) => <Link key={t.id} href={`/templates/${t.id}`}><Badge>{t.name}</Badge></Link>)}</div>
          </div>
        )}
        <KitHistory id={k.id} canEdit={canEdit} onRestore={(b, v) => { setDraft(b); setNote(`Khôi phục version ${v}`); }} />
      </aside>
    </div>
  );
}

function Color({ label, value, onChange }: { label: string; value: string; onChange: (v: string) => void }) {
  return (
    <div className="grid gap-1.5 text-sm">
      <span className="font-medium">{label}</span>
      <div className="flex items-center gap-2">
        <input type="color" aria-label={`${label}: chọn màu`} value={HEX.test(value) ? value : "#000000"} onChange={(e) => onChange(e.target.value)}
          className="h-10 w-12 cursor-pointer rounded-lg border border-line bg-surface p-1" />
        <input aria-label={`${label}: mã màu`} value={value} maxLength={7} onChange={(e) => onChange(e.target.value.trim())}
          className={`h-10 w-28 rounded-lg border bg-surface px-3 font-mono text-sm ${HEX.test(value) ? "border-line" : "border-danger"}`} />
      </div>
    </div>
  );
}

/** Free server-drawn sample of the copy, logo and button with an unsaved kit. */
function Sample({ kit }: { kit: BrandKit }) {
  const sample = useOverlaySample();
  const [src, setSrc] = useState("");
  const key = JSON.stringify(kit);
  useEffect(() => {
    const t = setTimeout(() => sample.mutate({ data: { layout: SAMPLE_LAYOUT, kit } }, {
      onSuccess: (blob) => setSrc((old) => { if (old) URL.revokeObjectURL(old); return URL.createObjectURL(blob); }),
    }), 400);
    return () => clearTimeout(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- key captures the kit
  }, [key]);
  useEffect(() => () => { if (src) URL.revokeObjectURL(src); }, [src]);
  return (
    <div className="grid gap-2">
      <div className="overflow-hidden rounded-lg border border-line bg-[#5b6b78]" style={{ aspectRatio: "16 / 9" }}>
        {src && <img src={src} alt="Mẫu banner với chữ, logo và nút của brand kit" className={`h-full w-full ${sample.isPending ? "opacity-70" : ""}`} />}
      </div>
      <Alert>{errorMessage(sample.error)}</Alert>
    </div>
  );
}

function KitHistory({ id, canEdit, onRestore }: { id: string; canEdit: boolean; onRestore: (b: BrandKit, v: number) => void }) {
  const versions = useListBrandKitVersions(id);
  const [selected, setSelected] = useState(0);
  const version = useGetBrandKitVersion(id, selected, { query: { enabled: selected > 0 } });
  const latest = useMemo(() => Math.max(0, ...(versions.data ?? []).map((v) => v.version)), [versions.data]);
  return (
    <details className="grid gap-2">
      <summary className="cursor-pointer text-sm font-semibold">Lịch sử version</summary>
      <ol className="mt-2 grid gap-1">
        {versions.data?.map((v) => (
          <li key={v.version} className="flex items-center justify-between gap-2 rounded-lg px-3 py-2 text-sm hover:bg-surface">
            <span><span className="font-medium">v{v.version}</span> {v.note || <span className="text-muted">(không ghi chú)</span>}
              <span className="block text-xs text-muted">{v.author || "?"}, {new Date(v.createdAt).toLocaleString("vi-VN")}</span></span>
            {canEdit && v.version !== latest && (
              <Button variant="ghost" disabled={selected === v.version && version.isPending} onClick={() => setSelected(v.version)}>Xem lại</Button>
            )}
          </li>
        ))}
      </ol>
      {version.data && selected > 0 && (
        <div className="grid gap-2 rounded-lg border border-line p-3">
          <span className="text-sm font-medium">v{version.data.version}</span>
          <Sample kit={version.data.body} />
          <Button variant="secondary" className="justify-self-start" onClick={() => { onRestore(version.data.body, version.data.version); setSelected(0); }}>Khôi phục vào bản đang sửa</Button>
        </div>
      )}
    </details>
  );
}
