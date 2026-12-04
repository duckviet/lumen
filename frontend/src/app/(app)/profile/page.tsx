"use client";

import { useState, type FormEvent } from "react";
import { useChangePassword, useGetMe } from "@/shared/api/generated/api";
import {Alert, Button, Field, PageHeader, errorMessage} from "@/shared/ui/ui";

export default function ProfilePage() {
  const me = useGetMe();
  const change = useChangePassword();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const mismatch = confirm !== "" && confirm !== next ? "Mật khẩu nhập lại không khớp" : undefined;

  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (mismatch) return;
    change.mutate({ data: { currentPassword: current, newPassword: next } }, {
      onSuccess: () => { setCurrent(""); setNext(""); setConfirm(""); },
    });
  };

  return (
    <section className="max-w-2xl">
      <PageHeader title="Hồ sơ" description={<>{me.data?.email}, quyền {me.data?.role === "admin" ? "Admin" : "Editor"}</>} />
      <form onSubmit={submit} className="mt-8 grid gap-4 rounded-xl border border-line bg-surface p-6 shadow-card">
        <h2 className="font-semibold">Đổi mật khẩu</h2>
        <Field label="Mật khẩu hiện tại" type="password" autoComplete="current-password" required value={current} onChange={(e) => setCurrent(e.target.value)} />
        <Field label="Mật khẩu mới" type="password" autoComplete="new-password" required minLength={12} hint="Ít nhất 12 ký tự" value={next} onChange={(e) => setNext(e.target.value)} />
        <Field label="Nhập lại mật khẩu mới" type="password" autoComplete="new-password" required value={confirm} error={mismatch} onChange={(e) => setConfirm(e.target.value)} />
        <Alert>{errorMessage(change.error)}</Alert>
        {change.isSuccess && <p role="status" className="text-sm text-muted">Đã đổi mật khẩu. Các thiết bị khác đã bị đăng xuất.</p>}
        <Button type="submit" disabled={change.isPending || !!mismatch} className="justify-self-start">Lưu mật khẩu</Button>
      </form>
    </section>
  );
}
