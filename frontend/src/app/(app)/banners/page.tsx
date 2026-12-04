"use client";

import Link from "next/link";
import { FlagBannerIcon, PlusIcon } from "@phosphor-icons/react";
import { useGetTemplate, useListBanners } from "@/shared/api/generated/api";
import type { Banner, Layout } from "@/shared/api/generated/model";
import { Alert, Badge, PageHeader, buttonLinkClass, errorMessage } from "@/shared/ui/ui";


export default function BannersPage() {
  const banners = useListBanners();
  const template = useGetTemplate();
  const layouts = template.data?.body.layouts ?? [];
  return (
    <div className="grid gap-8">
      <PageHeader title="Banner" description="Banner promotion và ảnh bìa bài viết. AI vẽ nền, chữ và logo vẽ bằng font thật nên luôn đúng dấu."
        actions={<Link href="/banners/new" className={buttonLinkClass}><PlusIcon size={16} weight="bold" />Thêm banner</Link>} />
      <Alert>{errorMessage(banners.error)}</Alert>
      {banners.isPending && <div className="h-48 animate-pulse rounded-xl bg-surface" />}
      {banners.data?.length === 0 && (
        <div className="grid justify-items-center gap-3 rounded-xl border border-dashed border-line px-6 py-16 text-center">
          <span className="grid size-12 place-items-center rounded-full bg-accent-soft text-accent-strong"><FlagBannerIcon size={24} weight="duotone" /></span>
          <p className="font-medium">Chưa có banner nào</p>
          <p className="max-w-sm text-sm text-muted">Chọn layout theo vị trí trên site, mô tả cảnh rồi nhập chữ.</p>
          <Link href="/banners/new" className={`${buttonLinkClass} mt-2`}><PlusIcon size={16} weight="bold" />Thêm banner đầu tiên</Link>
        </div>
      )}
      <div className="grid gap-5 md:grid-cols-2">
        {banners.data?.map((b) => <BannerCard key={b.id} banner={b} layout={layouts.find((l) => l.name === b.layout)} />)}
      </div>
    </div>
  );
}

/** Miniature of the layout in the workspace's banner colours, copy placed in the text zone in the banner's own type. */
function BannerCard({ banner: b, layout: l }: { banner: Banner; layout?: Layout }) {
  const z = l?.overlay ? l.textZone : undefined;
  const ratio = l ? l.width / l.height : 16 / 9;
  // Every card shares a 16:9 frame; the preview keeps the layout's real ratio inside it.
  const fit = ratio >= 16 / 9 ? { width: "100%", aspectRatio: `${ratio}` } : { height: "100%", aspectRatio: `${ratio}` };
  return (
    <Link href={`/banners/${b.id}`} className="group overflow-hidden rounded-xl border border-line bg-surface shadow-card transition duration-300 hover:-translate-y-1 hover:shadow-lift">
      <div className="grid aspect-[16/9] place-items-center bg-surface-2 p-4">
      <div aria-hidden className="relative overflow-hidden rounded-md bg-[radial-gradient(120%_120%_at_100%_0%,#1d4166,#0e243d_60%)] shadow-card transition duration-500 [container-type:inline-size] group-hover:scale-[1.02]" style={fit}>
        {z && (
          <div className="absolute flex flex-col justify-center gap-[1.5cqw]" style={{ left: `${z.x}%`, top: `${z.y}%`, width: `${z.w}%`, height: `${z.h}%` }}>
            {b.text.tagline && <p className="truncate text-[3cqw] italic text-[#ebd0a0]/80">{b.text.tagline}</p>}
            <p className="line-clamp-3 font-display text-[5.5cqw] font-semibold uppercase leading-[1.05] text-[#ebd0a0]">{b.text.headline || b.title}</p>
            {b.text.subline && <p className="truncate text-[2.6cqw] text-white/85">{b.text.subline}</p>}
            {b.text.cta && <span className="w-fit rounded-full bg-[#cf9c51] px-[2.4cqw] py-[0.8cqw] text-[2.2cqw] font-semibold text-[#0e243d]">{b.text.cta}</span>}
          </div>
        )}
        {!z && <p className="absolute inset-0 grid place-items-center text-sm text-white/50">Ảnh không chữ</p>}
      </div>
      </div>
      <div className="flex items-center justify-between gap-3 p-4">
        <div className="min-w-0">
          <p className="truncate font-semibold">{b.title}</p>
          <p className="truncate font-mono text-xs text-muted">{b.slug}</p>
        </div>
        <Badge tone={l ? "accent" : "danger"}>{l ? `${b.layout} ${l.width}×${l.height}` : `${b.layout} (đã xoá)`}</Badge>
      </div>
    </Link>
  );
}
