"use client";

import { useRouter } from "next/navigation";
import { useCreateBanner } from "@/shared/api/generated/api";
import Link from "next/link";
import { Card, PageHeader } from "@/shared/ui/ui";
import { BannerForm } from "../banner-form";

export default function NewBannerPage() {
  const router = useRouter();
  const create = useCreateBanner({ mutation: { onSuccess: (b) => router.replace(`/banners/${b.id}`) } });
  return (
    <section className="grid max-w-4xl gap-8">
      <PageHeader title="Thêm banner" description="Chọn layout theo vị trí hiển thị trên site. Vùng vàng là chỗ đặt chữ, khung nét đứt là phần còn thấy khi site crop."
        back={<Link href="/banners" className="text-muted hover:text-foreground">← Banner</Link>} />
      <Card className="p-6">
        <BannerForm isNew initial={{ title: "", layout: "" }} pending={create.isPending} error={create.error} submitLabel="Tạo banner" onSubmit={(data) => create.mutate({ data })} />
      </Card>
    </section>
  );
}
