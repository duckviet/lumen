"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import { CopySimpleIcon, PaletteIcon, PlusIcon } from "@phosphor-icons/react";
import { getListBrandKitsQueryKey, useCreateBrandKit, useGetMe, useListBrandKits } from "@/shared/api/generated/api";
import type { BrandKitSummary } from "@/shared/api/generated/model";
import { Alert, Badge, Button, PageHeader, errorMessage } from "@/shared/ui/ui";
import { Sample } from "./kit";

export default function BrandKitsPage() {
  const qc = useQueryClient();
  const router = useRouter();
  const kits = useListBrandKits();
  const me = useGetMe();
  const canEdit = me.data?.role === "admin";
  const create = useCreateBrandKit({ mutation: { onSuccess: (k) => { qc.invalidateQueries({ queryKey: getListBrandKitsQueryKey() }); router.push(`/brand/${k.id}`); } } });
  const add = () => create.mutate({ data: { name: `Brand kit ${(kits.data?.length ?? 0) + 1}` } });

  return (
    <div className="grid gap-8">
      <PageHeader title="Brand kit"
        description="Logo, màu, font và nút vẽ trên banner, cùng phong cách chung gửi cho AI. Mỗi template chọn một brand kit; không chọn thì dùng bộ có sẵn."
        actions={canEdit && <Button disabled={create.isPending} onClick={add}><PlusIcon size={16} weight="bold" />Tạo brand kit</Button>} />
      <Alert>{errorMessage(kits.error ?? create.error)}</Alert>
      {kits.isPending && (
        <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          {[0, 1, 2].map((i) => <div key={i} className="aspect-[4/3] animate-pulse rounded-xl bg-surface motion-reduce:animate-none" />)}
        </div>
      )}
      {kits.data?.length === 0 && (
        <div className="grid justify-items-center gap-3 rounded-xl border border-dashed border-line px-6 py-16 text-center">
          <span className="grid size-12 place-items-center rounded-full bg-accent-soft text-accent-strong"><PaletteIcon size={24} weight="duotone" /></span>
          <p className="font-medium">Đang dùng bộ có sẵn (Trần Vàng)</p>
          <div className="w-full max-w-md"><Sample /></div>
          <p className="max-w-sm text-sm text-muted">Tạo brand kit để tải logo của bạn lên, đổi màu và font. Bản tạo ra bắt đầu từ bộ có sẵn.</p>
          {canEdit && <Button className="mt-2" disabled={create.isPending} onClick={add}><PlusIcon size={16} weight="bold" />Tạo brand kit đầu tiên</Button>}
        </div>
      )}
      <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        {kits.data?.map((k) => (
          <KitCard key={k.id} k={k} canEdit={canEdit} busy={create.isPending}
            onDuplicate={() => create.mutate({ data: { name: `${k.name} (bản sao)`, fromId: k.id } })} />
        ))}
      </ul>
    </div>
  );
}

function KitCard({ k, canEdit, busy, onDuplicate }: { k: BrandKitSummary; canEdit: boolean; busy: boolean; onDuplicate: () => void }) {
  return (
    <li className="group grid content-start overflow-hidden rounded-xl border border-line bg-surface shadow-card">
      <Link href={`/brand/${k.id}`} aria-label={`Mở ${k.name}`} className="block">
        <Sample brandKitId={k.id} framed={false} />
      </Link>
      <div className="grid gap-3 p-4">
        <Link href={`/brand/${k.id}`} className="font-semibold hover:underline">{k.name}</Link>
        <div className="flex flex-wrap gap-1.5">
          <Badge>{k.version ? `v${k.version}` : "Chưa lưu"}</Badge>
          <Badge tone={k.templates ? "accent" : "neutral"}>{k.templates} template</Badge>
        </div>
        {canEdit && (
          <div className="border-t border-line pt-3">
            <Button variant="ghost" disabled={busy} onClick={onDuplicate}><CopySimpleIcon size={16} />Nhân bản</Button>
          </div>
        )}
      </div>
    </li>
  );
}
