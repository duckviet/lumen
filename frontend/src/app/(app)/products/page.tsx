"use client";

import Link from "next/link";
import { FishIcon, PlusIcon } from "@phosphor-icons/react";
import { useListProducts } from "@/shared/api/generated/api";
import type { Product } from "@/shared/api/generated/model";
import { Alert, Badge, PageHeader, buttonLinkClass, errorMessage } from "@/shared/ui/ui";


export default function ProductsPage() {
  const products = useListProducts();
  return (
    <div className="grid gap-8">
      <PageHeader title="Sản phẩm" description="Ảnh gốc và fidelity locks quyết định độ trung thực của ảnh AI. Mỗi scene cần ảnh chụp đúng góc."
        actions={<Link href="/products/new" className={buttonLinkClass}><PlusIcon size={16} weight="bold" />Thêm sản phẩm</Link>} />
      <Alert>{errorMessage(products.error)}</Alert>
      {products.isPending && (
        <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          {[0, 1, 2].map((i) => <div key={i} className="aspect-[4/5] animate-pulse rounded-xl bg-surface" />)}
        </div>
      )}
      {products.data?.length === 0 && (
        <div className="grid justify-items-center gap-3 rounded-xl border border-dashed border-line px-6 py-16 text-center">
          <span className="grid size-12 place-items-center rounded-full bg-accent-soft text-accent-strong"><FishIcon size={24} weight="duotone" /></span>
          <p className="font-medium">Chưa có sản phẩm nào</p>
          <p className="max-w-sm text-sm text-muted">Thêm sản phẩm, upload ảnh gốc rồi tạo ảnh nháp để chỉnh prompt.</p>
          <Link href="/products/new" className={`${buttonLinkClass} mt-2`}><PlusIcon size={16} weight="bold" />Thêm sản phẩm đầu tiên</Link>
        </div>
      )}
      <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        {products.data?.map((p) => <ProductCard key={p.id} product={p} />)}
      </div>
    </div>
  );
}

function ProductCard({ product: p }: { product: Product }) {
  const cover = p.sources.find((s) => s.scene === "source") ?? p.sources[0];
  const hasFallback = p.sources.some((x) => x.scene === "source");
  const missing = p.sources.length === 0 || p.scenes.some((s) => !hasFallback && !p.sources.some((x) => x.scene === s));
  return (
    <Link href={`/products/${p.id}`} className="group overflow-hidden rounded-xl border border-line bg-surface shadow-card transition duration-300 hover:-translate-y-1 hover:shadow-lift">
      <div className="relative aspect-[4/3] overflow-hidden bg-surface-2">
        {cover ? <img src={cover.thumbUrl} alt={p.name} loading="lazy" className="h-full w-full object-cover transition duration-500 group-hover:scale-[1.04]" />
          : <div className="grid h-full place-items-center text-muted"><FishIcon size={40} weight="thin" /></div>}
        {missing && <span className="absolute left-3 top-3"><Badge tone="danger">Thiếu ảnh gốc</Badge></span>}
      </div>
      <div className="grid gap-3 p-4">
        <div>
          <p className="font-semibold leading-snug">{p.name}</p>
          <p className="mt-0.5 font-mono text-xs text-muted">{p.sku}</p>
        </div>
        <div className="flex flex-wrap gap-1.5">
          {p.scenes.length ? p.scenes.map((s) => <Badge key={s} tone="accent">{s}</Badge>) : <Badge>Chưa chọn scene</Badge>}
          {p.locks.length > 0 && <Badge>{p.locks.length} lock</Badge>}
        </div>
      </div>
    </Link>
  );
}
