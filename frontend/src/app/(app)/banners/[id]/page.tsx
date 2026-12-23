"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";
import {
  getGetBannerQueryKey, getListBannerGenerationsQueryKey, getListBannersQueryKey, useDeleteBanner, useGetBanner, useUpdateBanner,
} from "@/shared/api/generated/api";
import type { Banner, BannerInput } from "@/shared/api/generated/model";
import {Alert, Badge, Button, Card, PageHeader, SectionTitle, errorMessage} from "@/shared/ui/ui";
import { GeneratePanel } from "../../generate-panel";
import { BannerForm } from "../banner-form";
import { useTemplateFor } from "../../templates/use-template";

export default function BannerPage() {
  const { id } = useParams<{ id: string }>();
  const banner = useGetBanner(id);
  if (banner.isPending) return <div className="h-64 animate-pulse rounded-lg bg-surface motion-reduce:animate-none" aria-busy="true" />;
  if (banner.isError) return <Alert>{errorMessage(banner.error)}</Alert>;
  return <Editor key={banner.data.updatedAt} banner={banner.data} />;
}

function Editor({ banner: b }: { banner: Banner }) {
  const qc = useQueryClient();
  const router = useRouter();
  const template = useTemplateFor("banner", b.templateId);
  const layout = template.data?.body.layouts.find((l) => l.name === b.layout);
  const update = useUpdateBanner({
    mutation: {
      onSuccess: (next) => {
        qc.setQueryData(getGetBannerQueryKey(next.id), next);
        qc.invalidateQueries({ queryKey: getListBannersQueryKey() });
        qc.invalidateQueries({ queryKey: getListBannerGenerationsQueryKey(next.id) }); // text change => renders become stale
      },
    },
  });
  // An image's form copied back replaces the form values (remount via key); it is saved only by "Lưu thay đổi".
  const [draft, setDraft] = useState<{ n: number; values: BannerInput }>({ n: 0, values: b });
  const form = useRef<HTMLDivElement>(null);
  const remove = useDeleteBanner({ mutation: { onSuccess: () => { qc.invalidateQueries({ queryKey: getListBannersQueryKey() }); router.replace("/banners"); } } });

  return (
    <div className="grid gap-12">
      <PageHeader title={b.title} back={<Link href="/banners" className="text-muted hover:text-foreground">← Banner</Link>}
        description={<span className="flex flex-wrap items-center gap-2"><span className="font-mono">{b.slug}</span><Badge tone="accent">{b.layout}</Badge></span>} />
      <GeneratePanel kind="banner" id={b.id} defaultVariants={2} aspect={layout ? [layout.width, layout.height] : [16, 9]} current={b}
        onApply={(i) => {
          setDraft({ n: draft.n + 1, values: { ...b, title: i.title ?? b.title, layout: i.layout ?? b.layout, scene: i.scene, productIds: i.productIds, text: i.text, templateId: i.templateId === undefined ? b.templateId : i.templateId } });
          form.current?.scrollIntoView({ behavior: "smooth" });
        }}
        inputsKey={[b.layout, b.scene, ...b.productIds].join(",")}
        blocked={template.data && !layout ? `Layout "${b.layout}" không còn trong template. Chọn layout khác bên dưới.` : undefined} />
      <Card className="grid gap-6 p-6">
        <SectionTitle title="Nội dung banner" description="Sửa chữ không cần tạo ảnh lại: lưu xong bấm Render lại ở trên." />
        <div ref={form} className="grid scroll-mt-6 gap-4">
          {draft.n > 0 && <p role="status" className="text-sm text-muted">Đã điền form của ảnh đã chọn. Xem lại rồi bấm Lưu thay đổi.</p>}
          <BannerForm key={draft.n} isNew={false} initial={draft.values} pending={update.isPending} error={update.error} submitLabel="Lưu thay đổi" onSubmit={(data) => update.mutate({ id: b.id, data })} />
        </div>
      </Card>
      <section className="border-t border-line pt-6">
        <h2 className="text-lg font-semibold">Xoá banner</h2>
        <p className="mt-1 text-sm text-muted">Chỉ xoá được banner chưa có ảnh gen.</p>
        <Alert>{errorMessage(remove.error)}</Alert>
        <Button variant="danger" className="mt-4" disabled={remove.isPending} onClick={() => { if (confirm(`Xoá banner "${b.title}"?`)) remove.mutate({ id: b.id }); }}>Xoá banner</Button>
      </section>
    </div>
  );
}
