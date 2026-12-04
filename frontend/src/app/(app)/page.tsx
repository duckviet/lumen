"use client";

import Link from "next/link";
import { ArrowRightIcon, CameraIcon, SealCheckIcon, WarningCircleIcon } from "@phosphor-icons/react";
import type { Icon } from "@phosphor-icons/react";
import { useGetMe, useListProducts, useListReviewItems } from "@/shared/api/generated/api";
import { PageHeader, SectionTitle } from "@/shared/ui/ui";

/** Today's work as a list of concrete next steps; the shell's board already carries the numbers. */
export default function OverviewPage() {
  const me = useGetMe();
  const products = useListProducts();
  const reviews = useListReviewItems({ status: "all" });
  const pending = reviews.data?.filter((r) => r.status === "pending") ?? [];
  const approved = reviews.data?.filter((r) => r.status === "approved").slice(0, 8) ?? [];
  const noPhoto = products.data?.filter((p) => p.sources.length === 0) ?? [];
  const noScene = products.data?.filter((p) => p.sources.length > 0 && p.scenes.length === 0) ?? [];
  const name = me.data?.displayName.trim().split(/\s+/).at(-1) ?? "";

  const todo: { icon: Icon; title: string; detail: string; href: string; tone?: "alert" }[] = [
    ...(pending.length ? [{ icon: SealCheckIcon, title: `${pending.length} ảnh chờ duyệt`, detail: "Tick checklist rồi duyệt để xuất ảnh đưa lên shop.", href: "/review" }] : []),
    ...noPhoto.map((p) => ({ icon: CameraIcon, title: `${p.name}: chưa có ảnh gốc`, detail: "Upload ảnh chụp lộ trọn hàng, đúng góc của scene.", href: `/products/${p.id}`, tone: "alert" as const })),
    ...noScene.map((p) => ({ icon: WarningCircleIcon, title: `${p.name}: chưa chọn scene`, detail: "Chọn scene có ảnh gốc chụp đúng góc.", href: `/products/${p.id}` })),
  ];
  const loading = products.isPending || reviews.isPending;

  return (
    <div className="grid gap-10">
      <PageHeader title={`Chào ${name}`} description="Việc cần làm hôm nay và những ảnh vừa được duyệt." />

      <section className="grid gap-3">
        <SectionTitle title="Việc cần làm" />
        {loading ? <div className="h-32 animate-pulse rounded-xl bg-surface-2" /> : todo.length === 0 ? (
          <p className="rounded-xl border border-line bg-surface px-5 py-6 text-sm text-muted">
            Không còn việc nào. <Link href="/products/new" className="font-medium text-foreground underline underline-offset-4 hover:text-accent-strong">Thêm sản phẩm</Link> hoặc <Link href="/banners/new" className="font-medium text-foreground underline underline-offset-4 hover:text-accent-strong">tạo banner</Link> mới.
          </p>
        ) : (
          <ul className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-surface">
            {todo.map((t) => (
              <li key={t.href + t.title}>
                <Link href={t.href} className="group flex items-center gap-4 px-5 py-4 transition hover:bg-surface-2">
                  <span className={`grid size-9 shrink-0 place-items-center rounded-md ${t.tone === "alert" ? "bg-danger-soft text-danger" : "bg-accent-soft text-accent-strong"}`}><t.icon size={18} weight="bold" /></span>
                  <span className="min-w-0 flex-1">
                    <span className="block font-medium">{t.title}</span>
                    <span className="block text-sm text-muted">{t.detail}</span>
                  </span>
                  <ArrowRightIcon size={16} className="text-muted transition group-hover:translate-x-0.5 group-hover:text-foreground" />
                </Link>
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="grid gap-3">
        <SectionTitle title="Ảnh vừa duyệt" description="Đã lưu với tên chuẩn theo SKU, sẵn sàng đưa lên shop."
          action={approved.length > 0 && <Link href="/review" className="inline-flex items-center gap-1 text-sm font-medium text-accent-strong underline-offset-4 hover:underline">Xem tất cả <ArrowRightIcon size={14} /></Link>} />
        {reviews.isPending ? <div className="h-40 animate-pulse rounded-xl bg-surface-2" /> : approved.length === 0 ? (
          <p className="rounded-xl border border-dashed border-line px-5 py-6 text-sm text-muted">Chưa có ảnh nào được duyệt. Ảnh Final sau khi tick đủ checklist sẽ hiện ở đây.</p>
        ) : (
          <div className="grid grid-cols-2 gap-4 md:grid-cols-4">
            {approved.map((r) => (
              <a key={r.generationId} href={r.exportUrl} target="_blank" rel="noreferrer" className="group overflow-hidden rounded-xl border border-line bg-surface shadow-card transition hover:-translate-y-0.5 hover:shadow-lift">
                <div className="overflow-hidden bg-surface-2" style={{ aspectRatio: `${r.width} / ${r.height}` }}>
                  <img src={r.renderUrl} alt={`${r.title} ${r.scene}`} loading="lazy" className="h-full w-full object-cover transition duration-500 group-hover:scale-[1.03]" />
                </div>
                <div className="p-3">
                  <p className="truncate text-sm font-medium">{r.title}</p>
                  <p className="truncate text-xs text-muted">{r.exportUrl.split("/").pop()}</p>
                </div>
              </a>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
