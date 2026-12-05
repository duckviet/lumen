"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useGetBrandKit, useGetMe } from "@/shared/api/generated/api";
import { PageHeader } from "@/shared/ui/ui";
import { KitLoader } from "../kit";

export default function BrandKitPage() {
  const { id } = useParams<{ id: string }>();
  const kit = useGetBrandKit(id);
  const me = useGetMe();
  return (
    <div className="grid gap-8">
      <PageHeader title={kit.data?.name ?? "Brand kit"} back={<Link href="/brand" className="text-muted hover:text-foreground">← Brand kit</Link>}
        description={kit.data && `${kit.data.version ? `Version ${kit.data.version}` : "Chưa lưu version"}. Logo, màu, font và nút vẽ trên banner của mọi template dùng bộ này.`} />
      <KitLoader id={id} canEdit={me.data?.role === "admin"} />
    </div>
  );
}
