"use client";

import { useGetHealthReady } from "@/shared/api/generated/api";

export function HealthBadge() {
  const { data, isPending, isError } = useGetHealthReady();
  const label = isPending ? "Đang kiểm tra máy chủ…" : isError ? "Không kết nối được máy chủ" : `Máy chủ: ${data?.status}`;
  return (
    <p role="status" className="inline-block rounded-lg border border-line bg-surface px-3 py-2 text-sm">
      {label}
    </p>
  );
}
