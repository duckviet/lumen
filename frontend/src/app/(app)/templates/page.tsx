"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { CopySimpleIcon, PlusIcon, SparkleIcon, SwatchesIcon } from "@phosphor-icons/react";
import {
  getListTemplatesQueryKey, useCreateTemplate, useGetMe, useListTemplates, useSetDefaultTemplate, useUpdateTemplateMeta,
} from "@/shared/api/generated/api";
import type { TemplateSummary } from "@/shared/api/generated/model";
import { Alert, Badge, Button, PageHeader, errorMessage } from "@/shared/ui/ui";

export default function TemplatesPage() {
  const qc = useQueryClient();
  const router = useRouter();
  const list = useListTemplates();
  const me = useGetMe();
  const canEdit = me.data?.role === "admin";
  const [tag, setTag] = useState("");
  const [archived, setArchived] = useState(false);
  const refresh = () => qc.invalidateQueries({ queryKey: getListTemplatesQueryKey() });
  const create = useCreateTemplate({ mutation: { onSuccess: (t) => { refresh(); router.push(`/templates/${t.id}`); } } });
  const setDefault = useSetDefaultTemplate({ mutation: { onSuccess: refresh } });
  const meta = useUpdateTemplateMeta({ mutation: { onSuccess: refresh } });

  const all = list.data ?? [];
  const tags = [...new Set(all.flatMap((t) => t.tags))].sort();
  const shown = all.filter((t) => t.archived === archived && (!tag || t.tags.includes(tag)));
  const error = create.error ?? setDefault.error ?? meta.error;

  return (
    <div className="grid gap-8">
      <PageHeader title="Template"
        description="Mỗi template là một phong cách ảnh: nền, ánh sáng, góc chụp, bố cục banner. Sản phẩm và banner chọn template riêng, không chọn thì dùng template mặc định."
        actions={canEdit && (
          <div className="flex flex-wrap gap-2">
            <Link href="/brand" className="inline-flex h-10 items-center gap-2 rounded-lg border border-line px-4 text-sm font-medium hover:bg-surface">
              <SwatchesIcon size={16} />Brand kit
            </Link>
            <Button disabled={create.isPending} onClick={() => create.mutate({ data: { name: "Template mới" } })}>
              <PlusIcon size={16} weight="bold" />Tạo template
            </Button>
          </div>
        )} />
      <Alert>{errorMessage(list.error ?? error)}</Alert>

      <div className="flex flex-wrap items-center gap-2" role="group" aria-label="Lọc">
        {["", ...tags].map((t) => (
          <button key={t || "all"} type="button" aria-pressed={tag === t} onClick={() => setTag(t)}
            className={`h-8 rounded-full border px-3 text-sm ${tag === t ? "border-accent bg-accent-soft text-accent-strong" : "border-line hover:bg-surface"}`}>
            {t || "Tất cả"}
          </button>
        ))}
        <label className="ml-auto flex items-center gap-2 text-sm text-muted">
          <input type="checkbox" className="accent-[var(--accent)]" checked={archived} onChange={(e) => setArchived(e.target.checked)} />
          Xem template đã lưu trữ
        </label>
      </div>

      {list.isPending && <div className="grid gap-5 sm:grid-cols-2 xl:grid-cols-3">{[0, 1, 2].map((i) => <div key={i} className="aspect-[4/3] animate-pulse rounded-xl bg-surface motion-reduce:animate-none" />)}</div>}
      {list.data && shown.length === 0 && (
        <p className="rounded-xl border border-dashed border-line px-6 py-12 text-center text-sm text-muted">
          {archived ? "Không có template nào đã lưu trữ." : "Không có template nào khớp bộ lọc."}
        </p>
      )}
      <ul className="grid gap-5 sm:grid-cols-2 xl:grid-cols-3">
        {shown.map((t) => (
          <TemplateCard key={t.id} t={t} canEdit={canEdit} busy={create.isPending || setDefault.isPending || meta.isPending}
            onDuplicate={() => create.mutate({ data: { name: `${t.name} (bản sao)`, tags: t.tags, brandKitId: t.brandKitId, fromId: t.id } })}
            onDefault={() => setDefault.mutate({ id: t.id })}
            onArchive={() => {
              if (t.archived || confirm(`Lưu trữ "${t.name}"? ${t.products + t.banners > 0 ? `${t.products} sản phẩm và ${t.banners} banner vẫn dùng nó cho tới khi đổi template.` : ""}`))
                meta.mutate({ id: t.id, data: { name: t.name, tags: t.tags, brandKitId: t.brandKitId, archived: !t.archived } });
            }} />
        ))}
      </ul>
    </div>
  );
}

function TemplateCard({ t, canEdit, busy, onDuplicate, onDefault, onArchive }: {
  t: TemplateSummary; canEdit: boolean; busy: boolean; onDuplicate: () => void; onDefault: () => void; onArchive: () => void;
}) {
  const used = [t.products && `${t.products} sản phẩm`, t.banners && `${t.banners} banner`].filter(Boolean).join(", ");
  return (
    <li className="group grid content-start overflow-hidden rounded-xl border border-line bg-surface shadow-card">
      <Link href={`/templates/${t.id}`} className="relative block aspect-[4/3] overflow-hidden bg-[#0e243d]">
        {t.coverUrl
          ? <img src={t.coverUrl} alt={`Ảnh minh hoạ của ${t.name}`} loading="lazy" className="h-full w-full object-cover transition-transform duration-300 group-hover:scale-[1.02] motion-reduce:transition-none" />
          : <span className="grid h-full place-items-center gap-1 px-6 text-center text-sm text-white/70">
              <SparkleIcon size={28} weight="duotone" className="text-white/50" />
              Chưa có ảnh minh hoạ. Mở template và tạo ảnh xem thử.
            </span>}
      </Link>
      <div className="grid gap-3 p-4">
        <div className="flex items-start justify-between gap-3">
          <Link href={`/templates/${t.id}`} className="font-semibold hover:underline">{t.name}</Link>
          {t.isDefault && <Badge tone="accent">Mặc định</Badge>}
        </div>
        <p className="text-sm text-muted">
          {t.version ? `Version ${t.version}` : "Chưa lưu version"}{used ? `. Đang dùng cho ${used}.` : t.isDefault ? ". Dùng cho mọi sản phẩm không chọn template." : "."}
        </p>
        {t.tags.length > 0 && <div className="flex flex-wrap gap-1.5">{t.tags.map((x) => <Badge key={x}>{x}</Badge>)}</div>}
        {canEdit && (
          <div className="flex flex-wrap gap-2 border-t border-line pt-3">
            <Button variant="ghost" disabled={busy} onClick={onDuplicate}><CopySimpleIcon size={16} />Nhân bản</Button>
            {!t.isDefault && !t.archived && <Button variant="ghost" disabled={busy} onClick={onDefault}>Đặt làm mặc định</Button>}
            {!t.isDefault && <Button variant="ghost" disabled={busy} onClick={onArchive}>{t.archived ? "Khôi phục" : "Lưu trữ"}</Button>}
          </div>
        )}
      </div>
    </li>
  );
}
