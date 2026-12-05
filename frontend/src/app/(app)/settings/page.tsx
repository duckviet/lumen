"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { getGetSettingsQueryKey, useGetMe, useGetSettings, useUpdateSettings } from "@/shared/api/generated/api";
import type { Settings } from "@/shared/api/generated/model";
import {Alert, Button, Field, PageHeader, Select, errorMessage} from "@/shared/ui/ui";

export default function SettingsPage() {
  const settings = useGetSettings();
  const me = useGetMe();
  if (settings.isPending) return <div className="h-64 animate-pulse rounded-lg bg-surface motion-reduce:animate-none" aria-busy="true" />;
  if (settings.isError) return <Alert>{errorMessage(settings.error)}</Alert>;
  return <Form initial={settings.data} canEdit={me.data?.role === "admin"} />;
}

function Form({ initial, canEdit }: { initial: Settings; canEdit: boolean }) {
  const qc = useQueryClient();
  const [s, setS] = useState(initial);
  const update = useUpdateSettings({ mutation: { onSuccess: (next) => { qc.setQueryData(getGetSettingsQueryKey(), next); setS(next); } } });
  const provider = s.providers.find((p) => p.name === s.provider);

  return (
    <section className="max-w-2xl">
      <PageHeader title="Cài đặt" description={<>Provider và model dùng cho các job tạo ảnh mới. API key chỉ nằm trên server.{!canEdit && " Chỉ admin được sửa."}</>} />
      <form className="mt-8 grid gap-5 rounded-xl border border-line bg-surface p-6 shadow-card" onSubmit={(e) => { e.preventDefault(); update.mutate({ data: { provider: s.provider, model: s.model, budgetUsd: s.budgetUsd, concurrency: s.concurrency } }); }}>
        <fieldset disabled={!canEdit} className="grid gap-5">
          <Select label="Provider" value={s.provider} onChange={(e) => {
            const p = s.providers.find((x) => x.name === e.target.value);
            setS({ ...s, provider: e.target.value, model: p?.models[0]?.id ?? "" });
          }}>
            {s.providers.map((p) => <option key={p.name} value={p.name} disabled={!p.configured}>{p.label}{p.configured ? "" : " (chưa có API key)"}</option>)}
          </Select>
          <Select label="Model" value={s.model} onChange={(e) => setS({ ...s, model: e.target.value })}>
            {provider?.models.map((m) => (
              <option key={m.id} value={m.id}>
                {m.label}{m.draftUsd != null && m.finalUsd != null ? ` · Nháp ~$${m.draftUsd.toFixed(3)} · Final ~$${m.finalUsd.toFixed(2)}` : ""}
              </option>
            ))}
          </Select>
          <p className="-mt-3 text-xs text-muted">Giá ước tính cho một ảnh sản phẩm, gồm một ảnh gốc gửi kèm. Chi phí thật lấy theo hoá đơn của provider sau khi tạo.</p>
          <div className="grid gap-5 sm:grid-cols-2 sm:items-start">
            <Field label="Trần ngân sách tháng (USD)" type="number" min={0} step={0.5} value={s.budgetUsd}
              onChange={(e) => setS({ ...s, budgetUsd: Number(e.target.value) })} hint="Job bị chặn nếu ước tính vượt trần" />
            <Field label="Số request song song" type="number" min={1} max={10} value={s.concurrency}
              onChange={(e) => setS({ ...s, concurrency: Number(e.target.value) })} hint="1 đến 10, tuỳ rate limit tài khoản" />
          </div>
        </fieldset>
        {provider && !provider.configured && <Alert>Provider này chưa có API key trên server. Thêm biến môi trường rồi khởi động lại API.</Alert>}
        <Alert>{errorMessage(update.error)}</Alert>
        {update.isSuccess && <p role="status" className="text-sm text-muted">Đã lưu.</p>}
        {canEdit && <Button type="submit" disabled={update.isPending} className="justify-self-start">Lưu cài đặt</Button>}
      </form>
    </section>
  );
}
