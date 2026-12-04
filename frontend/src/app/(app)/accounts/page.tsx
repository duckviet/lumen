"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { getListAccountsQueryKey, useCreateAccount, useGetMe, useListAccounts, useUpdateAccount } from "@/shared/api/generated/api";
import type { Account, Role } from "@/shared/api/generated/model";
import {Alert, Button, Field, PageHeader, Select, errorMessage} from "@/shared/ui/ui";

export default function AccountsPage() {
  const me = useGetMe();
  const list = useListAccounts({ query: { enabled: me.data?.role === "admin" } });
  if (me.data && me.data.role !== "admin") return <p>Chỉ admin xem được trang này.</p>;
  return (
    <div className="grid gap-10">
      <section>
        <PageHeader title="Tài khoản" description="Editor tạo và chạy ảnh. Admin thêm quyền duyệt, xuất ảnh, sửa template và cài đặt." />
        <div className="mt-6 grid gap-3">
          {list.isPending && <div className="h-24 animate-pulse rounded-lg bg-surface motion-reduce:animate-none" />}
          <Alert>{errorMessage(list.error)}</Alert>
          {list.data?.map((a) => <AccountRow key={a.id} account={a} self={a.id === me.data?.id} />)}
        </div>
      </section>
      <CreateAccount />
    </div>
  );
}

function AccountRow({ account, self }: { account: Account; self: boolean }) {
  const qc = useQueryClient();
  const update = useUpdateAccount({ mutation: { onSuccess: () => qc.invalidateQueries({ queryKey: getListAccountsQueryKey() }) } });
  const [password, setPassword] = useState("");
  const patch = (data: Parameters<typeof update.mutate>[0]["data"]) => update.mutate({ id: account.id, data });

  return (
    <article className={`grid gap-4 rounded-xl border border-line bg-surface p-5 shadow-card md:grid-cols-[1fr_auto] ${account.disabled ? "opacity-60" : ""}`}>
      <div>
        <p className="font-medium">{account.displayName}{self && <span className="text-muted"> (bạn)</span>}</p>
        <p className="text-sm text-muted">{account.email}{account.disabled && " · đã khoá"}</p>
      </div>
      <div className="flex flex-wrap items-end gap-2">
        <div className="w-32">
          <Select label="Role" value={account.role} disabled={update.isPending} onChange={(e) => patch({ role: e.target.value as Role })}>
            <option value="editor">Editor</option>
            <option value="admin">Admin</option>
          </Select>
        </div>
        <form className="flex items-end gap-2" onSubmit={(e: FormEvent) => { e.preventDefault(); patch({ password }); setPassword(""); }}>
          <div className="w-48">
            <Field label="Đặt mật khẩu mới" type="password" autoComplete="new-password" minLength={12} required value={password} onChange={(e) => setPassword(e.target.value)} />
          </div>
          <Button type="submit" variant="secondary" disabled={update.isPending}>Đặt</Button>
        </form>
        {!self && (
          <Button variant={account.disabled ? "secondary" : "danger"} disabled={update.isPending} onClick={() => patch({ disabled: !account.disabled })}>
            {account.disabled ? "Mở khoá" : "Khoá"}
          </Button>
        )}
      </div>
      {update.error && <div className="md:col-span-2"><Alert>{errorMessage(update.error)}</Alert></div>}
    </article>
  );
}

function CreateAccount() {
  const qc = useQueryClient();
  const create = useCreateAccount({ mutation: { onSuccess: () => { qc.invalidateQueries({ queryKey: getListAccountsQueryKey() }); setForm(empty); } } });
  const empty = { email: "", displayName: "", role: "editor" as Role, password: "" };
  const [form, setForm] = useState(empty);
  const set = (k: keyof typeof form) => (e: { target: { value: string } }) => setForm({ ...form, [k]: e.target.value });

  return (
    <section className="max-w-2xl rounded-xl border border-line bg-surface p-6 shadow-card">
      <h2 className="text-lg font-semibold">Thêm tài khoản</h2>
      <form className="mt-4 grid gap-4 md:grid-cols-2 md:items-start" onSubmit={(e) => { e.preventDefault(); create.mutate({ data: form }); }}>
        <Field label="Email" type="email" required value={form.email} onChange={set("email")} />
        <Field label="Tên hiển thị" required value={form.displayName} onChange={set("displayName")} />
        <Select label="Role" value={form.role} onChange={set("role")}>
          <option value="editor">Editor</option>
          <option value="admin">Admin</option>
        </Select>
        <Field label="Mật khẩu ban đầu" type="password" autoComplete="new-password" minLength={12} required hint="Ít nhất 12 ký tự, gửi riêng cho người dùng" value={form.password} onChange={set("password")} />
        <div className="md:col-span-2 grid gap-3">
          <Alert>{errorMessage(create.error)}</Alert>
          <Button type="submit" disabled={create.isPending} className="justify-self-start">Tạo tài khoản</Button>
        </div>
      </form>
    </section>
  );
}
