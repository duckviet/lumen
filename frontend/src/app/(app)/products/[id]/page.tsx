"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import { getGetProductQueryKey, getListProductsQueryKey, useDeleteProduct, useGetProduct, useUpdateProduct } from "@/shared/api/generated/api";
import type { Product, ProductInput } from "@/shared/api/generated/model";
import { useRef, useState } from "react";
import {Alert, Badge, Button, Card, PageHeader, SectionTitle, errorMessage} from "@/shared/ui/ui";
import { ProductForm } from "../product-form";
import { GeneratePanel } from "../../generate-panel";
import { SourceSlots } from "./source-slots";
import { SuggestPanel } from "./suggest-panel";

export default function ProductPage() {
  const { id } = useParams<{ id: string }>();
  const product = useGetProduct(id);
  if (product.isPending) return <div className="h-64 animate-pulse rounded-lg bg-surface motion-reduce:animate-none" aria-busy="true" />;
  if (product.isError) return <Alert>{errorMessage(product.error)}</Alert>;
  return <Editor key={product.data.updatedAt} product={product.data} />;
}

function Editor({ product: p }: { product: Product }) {
  const qc = useQueryClient();
  const router = useRouter();
  const refresh = (next: Product) => {
    qc.setQueryData(getGetProductQueryKey(next.id), next);
    qc.invalidateQueries({ queryKey: getListProductsQueryKey() });
  };
  const update = useUpdateProduct({ mutation: { onSuccess: refresh } });
  // An applied AI draft replaces the form values (remount via key); it is saved only by "Lưu thay đổi".
  const [draft, setDraft] = useState<{ n: number; values: ProductInput; from?: string }>({ n: 0, values: p });
  const form = useRef<HTMLDivElement>(null);
  const remove = useDeleteProduct({
    mutation: { onSuccess: () => { qc.invalidateQueries({ queryKey: getListProductsQueryKey() }); router.replace("/products"); } },
  });

  return (
    <div className="grid gap-12">
      <PageHeader title={p.name} back={<Link href="/products" className="text-muted hover:text-foreground">← Sản phẩm</Link>}
        description={<span className="flex flex-wrap items-center gap-2"><span className="font-mono">{p.sku}</span>{p.scenes.map((s) => <Badge key={s} tone="accent">{s}</Badge>)}</span>} />
      {/* xl+: inputs on the left stay in view (sticky) while results scroll on the right, so editing
          locks and judging images happen side by side. Below xl it is one column in workflow order. */}
      <div className="grid gap-12 xl:grid-cols-[minmax(0,25rem)_minmax(0,1fr)] xl:items-start xl:gap-8">
        <div className="grid gap-10 xl:sticky xl:top-6 xl:max-h-[calc(100dvh-3rem)] xl:overflow-y-auto xl:overscroll-contain xl:pr-1 xl:[scrollbar-gutter:stable]">
          <SourceSlots product={p} onChange={refresh} />
          <Card className="grid gap-6 p-6">
            <SectionTitle title="Thông tin và fidelity locks" description="Locks là những thứ AI phải giữ đúng như ảnh gốc. Sai số con hay màu vỏ là lỗi khách sẽ khiếu nại." />
            <div ref={form} className="grid scroll-mt-6 gap-6">
              <SuggestPanel product={p} onApply={(s) => setDraft({ n: draft.n + 1, values: { ...p, subject: s.subject || p.subject, locks: s.locks.length ? s.locks : p.locks, scenes: s.scenes.length ? s.scenes : p.scenes } })} />
              {draft.n > 0 && <p role="status" className="text-sm text-muted">Đã điền {draft.from ?? "gợi ý của AI"} vào form. Xem lại rồi bấm Lưu thay đổi.</p>}
              <ProductForm key={draft.n} isNew={false} initial={draft.values} pending={update.isPending} error={update.error} submitLabel="Lưu thay đổi"
                onSubmit={(data) => update.mutate({ id: p.id, data })} />
            </div>
          </Card>
        </div>
        <GeneratePanel kind="product" id={p.id} scenes={p.scenes} defaultVariants={2} key={p.scenes.join(",")} current={p}
          onApply={(i) => {
            setDraft({ n: draft.n + 1, from: "form của ảnh đã chọn", values: { ...p, name: i.name ?? p.name, subject: i.subject, type: i.type, locks: i.locks, accessories: i.accessories, scenes: i.scenes, templateId: i.templateId === undefined ? p.templateId : i.templateId } });
            form.current?.scrollIntoView({ behavior: "smooth" });
          }}
          inputsKey={p.sources.map((x) => x.scene + x.url).join(",")}
          blocked={p.scenes.length === 0 ? "Sản phẩm chưa chọn scene. Chọn scene trong phần thông tin sản phẩm."
            : p.locks.length === 0 ? "Sản phẩm chưa có lock nào (số con, màu vỏ, cách buộc…). Thêm locks rồi mới tạo ảnh." : undefined} />
      </div>
      <section className="border-t border-line pt-6">
        <h2 className="text-lg font-semibold">Xoá sản phẩm</h2>
        <p className="mt-1 text-sm text-muted">Xoá thông tin sản phẩm. Ảnh đã lưu trên R2 vẫn còn.</p>
        <Alert>{errorMessage(remove.error)}</Alert>
        <Button variant="danger" className="mt-4" disabled={remove.isPending}
          onClick={() => { if (confirm(`Xoá sản phẩm "${p.name}"?`)) remove.mutate({ id: p.id }); }}>
          Xoá sản phẩm
        </Button>
      </section>
    </div>
  );
}
