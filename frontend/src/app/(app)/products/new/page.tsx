"use client";

import { useRouter } from "next/navigation";
import { useCreateProduct } from "@/shared/api/generated/api";
import Link from "next/link";
import { Card, PageHeader } from "@/shared/ui/ui";
import { ProductForm } from "../product-form";

export default function NewProductPage() {
  const router = useRouter();
  const create = useCreateProduct({ mutation: { onSuccess: (p) => router.replace(`/products/${p.id}`) } });
  return (
    <section className="grid max-w-4xl gap-8">
      <PageHeader title="Thêm sản phẩm" description="Tạo xong bạn sẽ upload ảnh gốc ở trang sản phẩm, rồi nhờ AI gợi ý locks nếu cần."
        back={<Link href="/products" className="text-muted hover:text-foreground">← Sản phẩm</Link>} />
      <Card className="p-6">
        <ProductForm isNew initial={{ name: "" }} pending={create.isPending} error={create.error} submitLabel="Tạo sản phẩm" onSubmit={(data) => create.mutate({ data })} />
      </Card>
    </section>
  );
}
