"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import {
  getGetBannerQueryKey, getListBannerGenerationsQueryKey, getListBannersQueryKey, useDeleteBanner, useGetBanner, useGetTemplate, useUpdateBanner,
} from "@/shared/api/generated/api";
import type { Banner } from "@/shared/api/generated/model";
import {Alert, Badge, Button, Card, PageHeader, SectionTitle, errorMessage} from "@/shared/ui/ui";
import { GeneratePanel } from "../../generate-panel";
import { BannerForm } from "../banner-form";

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
  const template = useGetTemplate();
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
  const remove = useDeleteBanner({ mutation: { onSuccess: () => { qc.invalidateQueries({ queryKey: getListBannersQueryKey() }); router.replace("/banners"); } } });

  return (
    <div className="grid gap-12">
      <PageHeader title={b.title} back={<Link href="/banners" className="text-muted hover:text-foreground">← Banner</Link>}
        description={<span className="flex flex-wrap items-center gap-2"><span className="font-mono">{b.slug}</span><Badge tone="accent">{b.layout}</Badge></span>} />
      <GeneratePanel kind="banner" id={b.id} defaultVariants={3} aspect={layout ? [layout.width, layout.height] : [16, 9]}
        inputsKey={[b.layout, b.scene, ...b.productIds].join(",")}
        blocked={template.data && !layout ? `Layout "${b.layout}" không còn trong template. Chọn layout khác bên dưới.` : undefined} />
      <Card className="grid gap-6 p-6">
        <SectionTitle title="Nội dung banner" description="Sửa chữ không cần tạo ảnh lại: lưu xong bấm Render lại ở trên." />
        <div>
          <BannerForm isNew={false} initial={b} pending={update.isPending} error={update.error} submitLabel="Lưu thay đổi" onSubmit={(data) => update.mutate({ id: b.id, data })} />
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
