"use client";

import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import { useLogin } from "@/shared/api/generated/api";
import { Alert, Button, Field, Wordmark, errorMessage } from "@/shared/ui/ui";

export default function LoginPage() {
  const router = useRouter();
  const login = useLogin();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  const submit = (e: FormEvent) => {
    e.preventDefault();
    login.mutate(
      { data: { email, password } },
      {
        onSuccess: () => {
          const next = new URLSearchParams(window.location.search).get("next");
          router.replace(next?.startsWith("/") && !next.startsWith("//") ? next : "/");
        },
      },
    );
  };

  return (
    <main className="grid min-h-dvh lg:grid-cols-[1.1fr_1fr]">
      <section className="relative hidden overflow-hidden bg-board p-12 text-chalk lg:flex lg:flex-col lg:justify-between">
        <Wordmark className="text-4xl" />
        <div className="relative z-10 max-w-[48%]">
          <h1 className="font-display text-5xl font-semibold leading-[1.02] tracking-tight">Ảnh sản phẩm đẹp, đúng hàng thật.</h1>
          <p className="mt-4 text-sm leading-relaxed text-chalk-muted">AI thay nền và ánh sáng, giữ nguyên số con, màu vỏ, dây buộc. Chữ trên banner vẽ bằng font thật, ảnh nào cũng qua checklist trước khi lên shop.</p>
        </div>
        <figure className="pointer-events-none absolute right-10 top-1/2 w-[40%] max-w-xs -translate-y-1/2">
          <img src="/brand/showcase.webp" alt="Ảnh tôm sú do Lumen tạo cho shop Trần Vàng: nền đá slate, đá viên, tắc" className="block w-full rounded-lg" />
          <figcaption className="mt-3 text-xs text-chalk-muted">Ảnh do Lumen tạo cho shop Trần Vàng</figcaption>
        </figure>
        <p className="text-xs text-chalk-muted">Lumen, xưởng ảnh cho shop bán lẻ</p>
      </section>

      <section className="flex items-center justify-center px-4 py-12">
        <form onSubmit={submit} className="grid w-full max-w-sm animate-rise gap-5">
          <div className="lg:hidden"><span className="inline-block rounded-lg bg-board px-4 py-2"><Wordmark /></span></div>
          <div>
            <h2 className="font-display text-4xl font-semibold tracking-tight">Đăng nhập</h2>
            <p className="mt-1 text-sm text-muted">Dùng tài khoản admin cấp cho bạn.</p>
          </div>
          <Field label="Email" type="email" autoComplete="username" required value={email} onChange={(e) => setEmail(e.target.value)} />
          <Field label="Mật khẩu" type="password" autoComplete="current-password" required value={password} onChange={(e) => setPassword(e.target.value)} />
          <Alert>{errorMessage(login.error)}</Alert>
          <Button type="submit" disabled={login.isPending} className="h-11">{login.isPending ? "Đang đăng nhập…" : "Đăng nhập"}</Button>
        </form>
      </section>
    </main>
  );
}
