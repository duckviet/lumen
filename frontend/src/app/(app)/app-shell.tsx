"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useRef, useState, type ReactNode } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { CaretDoubleLeftIcon, CaretDoubleRightIcon, FishIcon, FlagBannerIcon, GearSixIcon, ListIcon, PaletteIcon, SealCheckIcon, SignOutIcon, SquaresFourIcon, SwatchesIcon, UsersThreeIcon, XIcon } from "@phosphor-icons/react";
import type { Icon } from "@phosphor-icons/react";
import { ApiError } from "@/shared/api/api-client";
import { useGetMe, useGetUsage, useListReviewItems, useLogout } from "@/shared/api/generated/api";
import type { Account } from "@/shared/api/generated/model";
import { Wordmark } from "@/shared/ui/ui";

const NAV: { href: string; label: string; icon: Icon; admin?: boolean }[] = [
  { href: "/", label: "Tổng quan", icon: SquaresFourIcon },
  { href: "/products", label: "Sản phẩm", icon: FishIcon },
  { href: "/banners", label: "Banner", icon: FlagBannerIcon },
  { href: "/review", label: "Duyệt ảnh", icon: SealCheckIcon },
  { href: "/templates", label: "Template", icon: SwatchesIcon },
  { href: "/brand", label: "Brand kit", icon: PaletteIcon },
  { href: "/settings", label: "Cài đặt", icon: GearSixIcon },
  { href: "/accounts", label: "Tài khoản", icon: UsersThreeIcon, admin: true },
];

/** Client-side gate: every page under (app) needs a session; 401 sends the user to /login. */
export function AppShell({ children }: { children: ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const me = useGetMe({ query: { retry: false } });
  const unauthenticated = me.error instanceof ApiError && me.error.status === 401;
  const [collapsed, setCollapsed] = useState(false);
  useEffect(() => setCollapsed(localStorage.getItem("rail") === "collapsed"), []);
  const toggle = () => { localStorage.setItem("rail", collapsed ? "open" : "collapsed"); setCollapsed(!collapsed); };

  useEffect(() => {
    if (unauthenticated) router.replace(`/login?next=${encodeURIComponent(pathname)}`);
  }, [unauthenticated, pathname, router]);

  if (me.isPending || unauthenticated) {
    return (
      <div className="flex min-h-dvh" aria-busy="true">
        <div className="hidden w-[264px] bg-board lg:block" />
        <div className="mx-auto mt-24 h-40 w-full max-w-5xl animate-pulse rounded-xl bg-surface-2" />
      </div>
    );
  }
  if (me.isError) {
    return <p role="alert" className="mx-auto mt-24 max-w-5xl px-4">Không kết nối được máy chủ: {me.error.message}</p>;
  }
  return (
    <div className={`min-h-dvh transition-[padding] ${collapsed ? "lg:pl-[72px]" : "lg:pl-[264px]"}`}>
      <Rail account={me.data} pathname={pathname} collapsed={collapsed} onToggle={toggle} />
      <main key={pathname} className="mx-auto w-full max-w-6xl animate-rise px-4 py-8 sm:px-6 lg:px-10 lg:py-10">{children}</main>
    </div>
  );
}

const usd = (n: number) => `$${n.toFixed(2)}`;

/** Unreadable signal: says so (visibly and to screen readers) and retries on click. */
function FigureError({ onRetry, className = "" }: { onRetry: () => void; className?: string }) {
  return (
    <button type="button" onClick={onRetry} title="Không tải được, bấm để thử lại" className={`tabular font-display font-semibold leading-none text-tag ${className}`}>
      —<span className="sr-only">Không tải được, bấm để thử lại</span>
    </button>
  );
}

/** A value turns over like a rewritten price only when it changes, never on first paint. */
function useTurnOver(value?: string) {
  const prev = useRef<string | undefined>(undefined);
  const changed = prev.current !== undefined && value !== undefined && prev.current !== value;
  useEffect(() => { if (value !== undefined) prev.current = value; }, [value]);
  return changed ? "animate-tick" : "";
}

function Figure({ value, error, onRetry, className = "" }: { value?: string; error: boolean; onRetry: () => void; className?: string }) {
  const turn = useTurnOver(value);
  if (error) return <FigureError onRetry={onRetry} className="text-[2.25rem]" />;
  return <span key={value} className={`tabular inline-block pr-px font-display text-[2.25rem] font-semibold leading-none [@media(max-height:760px)]:text-[1.9rem] ${turn} ${className}`}>{value ?? "…"}</span>;
}

/**
 * The stall's price board: today's numbers chalked straight onto the slate, one row each,
 * hairline rules between them. "Đang tạo" pulses while work runs; spend turns tag red near the cap.
 */
function Board({ compact = false }: { compact?: boolean }) {
  const pending = useListReviewItems({ status: "pending" }, { query: { refetchInterval: 30_000 } });
  const usage = useGetUsage({ query: { refetchInterval: (q) => ((q.state.data?.activeGenerations ?? 0) > 0 ? 3_000 : 20_000) } });
  const u = usage.data;
  const ratio = u ? u.monthSpentUsd / Math.max(u.budgetUsd, 0.01) : 0;
  const nearCap = ratio > 0.85;
  const today = new Date().toLocaleDateString("vi-VN", { day: "numeric", month: "numeric" });
  const row = `flex items-baseline justify-between gap-3 border-t border-chalk/15 ${compact ? "py-2" : "py-2.5 [@media(max-height:760px)]:py-1.5"}`;

  return (
    <section aria-label={`Bảng hôm nay ${today}`}>
      <h2 className="pb-2 font-display text-lg font-semibold leading-none text-chalk">Hôm nay <span className="tabular text-chalk-muted">{today}</span></h2>
      <dl className="border-b border-chalk/15">
        <Link href="/review" className={`${row} group`}>
          <dt className="text-sm text-chalk-muted group-hover:text-chalk">Chờ duyệt</dt>
          <dd><Figure value={pending.data ? String(pending.data.length) : undefined} error={pending.isError} onRetry={() => pending.refetch()} className="text-accent" /></dd>
        </Link>
        <div className={row}>
          <dt className="text-sm text-chalk-muted">Đang tạo</dt>
          <dd><Figure value={u ? String(u.activeGenerations) : undefined} error={usage.isError} onRetry={() => usage.refetch()}
            className={u?.activeGenerations ? "animate-pulse text-accent" : "text-chalk"} /></dd>
        </div>
        <div className={`${row} flex-wrap`}>
          <dt className="text-sm text-chalk-muted">Chi phí tháng</dt>
          <dd><Figure value={u ? usd(u.monthSpentUsd) : undefined} error={usage.isError} onRetry={() => usage.refetch()} className={nearCap ? "text-tag" : "text-accent"} /></dd>
          {u && (
            <div className="grid w-full gap-1">
              <div className="h-1 overflow-hidden rounded-full bg-chalk/10" role="meter" aria-label="Đã dùng so với trần" aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(Math.min(ratio, 1) * 100)}>
                <div className={`h-full ${nearCap ? "bg-tag" : "bg-accent"}`} style={{ width: `${Math.max(Math.min(ratio, 1) * 100, 2)}%` }} />
              </div>
              <p className="tabular text-xs text-chalk-muted">trên trần {usd(u.budgetUsd)}</p>
            </div>
          )}
        </div>
      </dl>
    </section>
  );
}

/** Mobile: the three numbers stay in view as one chalked strip under the bar. */
function BoardStrip() {
  const pending = useListReviewItems({ status: "pending" }, { query: { refetchInterval: 30_000 } });
  const usage = useGetUsage({ query: { refetchInterval: (q) => ((q.state.data?.activeGenerations ?? 0) > 0 ? 3_000 : 20_000) } });
  const u = usage.data;
  const nearCap = u ? u.monthSpentUsd / Math.max(u.budgetUsd, 0.01) > 0.85 : false;
  const cell = "flex items-baseline gap-1.5 text-xs text-chalk-muted";
  const fig = "tabular font-display text-xl font-semibold leading-none";
  const retryUsage = () => usage.refetch();
  return (
    <section className="flex items-center justify-between gap-3 border-t border-chalk/15 py-2" aria-label="Bảng hôm nay">
      {/* The whole cell is the link; on error the retry button stays outside it (no button inside a link). */}
      {pending.isError ? (
        <span className={cell}>Chờ duyệt <FigureError onRetry={() => pending.refetch()} className="text-xl" /></span>
      ) : (
        <Link href="/review" className={`${cell} min-h-6 py-1`}>Chờ duyệt <span className={`${fig} text-accent`}>{pending.data?.length ?? "…"}</span></Link>
      )}
      <span className={cell}>Đang tạo {usage.isError ? <FigureError onRetry={retryUsage} className="text-xl" /> : <span className={`${fig} ${u?.activeGenerations ? "animate-pulse text-accent" : "text-chalk"}`}>{u?.activeGenerations ?? "…"}</span>}</span>
      <span className={cell}>Chi phí {usage.isError ? <FigureError onRetry={retryUsage} className="text-xl" /> : <span className={`${fig} ${nearCap ? "text-tag" : "text-accent"}`}>{u ? usd(u.monthSpentUsd) : "…"}</span>}</span>
    </section>
  );
}

function Rail({ account, pathname, collapsed, onToggle }: { account: Account; pathname: string; collapsed: boolean; onToggle: () => void }) {
  const router = useRouter();
  const qc = useQueryClient();
  const [open, setOpen] = useState(false);
  const usage = useGetUsage();
  const logout = useLogout({ mutation: { onSettled: () => { qc.clear(); router.replace("/login"); } } });
  useEffect(() => setOpen(false), [pathname]);

  const navOf = (slim: boolean) => (
    <nav aria-label="Chính" className="grid gap-0.5">
      {NAV.filter((n) => !n.admin || account.role === "admin").map((n) => {
        const active = n.href === "/" ? pathname === "/" : pathname.startsWith(n.href);
        return (
          <Link key={n.href} href={n.href} aria-current={active ? "page" : undefined} title={slim ? n.label : undefined}
            className={`flex h-10 items-center gap-3 rounded-md ${slim ? "justify-center" : "px-3"} [@media(max-height:760px)]:h-8 text-[0.94rem] transition ${active ? "bg-chalk/[0.1] font-semibold text-chalk" : "text-chalk-muted hover:bg-chalk/[0.05] hover:text-chalk"}`}>
            <n.icon size={19} weight={active ? "fill" : "regular"} className={active ? "text-accent" : ""} />
            {slim ? <span className="sr-only">{n.label}</span> : n.label}
          </Link>
        );
      })}
    </nav>
  );

  const nav = navOf(false);

  // The open shop, lettered like the stall's sign.
  const workspace = (
    <p className="truncate border-b border-chalk/15 pb-3 font-display text-[1.6rem] font-semibold uppercase leading-none tracking-wide text-chalk">
      {usage.data?.workspaceName ?? "…"}
    </p>
  );

  const user = (
    <div className="mt-auto flex items-center gap-3 border-t border-chalk/10 pt-4 [@media(max-height:760px)]:pt-2">
      <Link href="/profile" className="flex min-w-0 flex-1 items-center gap-3 rounded-md p-1 hover:bg-chalk/[0.05]">
        <span aria-hidden className="grid size-9 shrink-0 place-items-center rounded-full bg-accent font-display text-lg font-bold text-accent-ink">
          {account.displayName.trim().split(/\s+/).at(-1)?.charAt(0).toUpperCase()}
        </span>
        <span className="min-w-0">
          <span className="block truncate text-sm font-medium text-chalk">{account.displayName}</span>
          <span className="block text-xs text-chalk-muted">{account.role === "admin" ? "Admin" : "Editor"}</span>
        </span>
      </Link>
      <button type="button" onClick={() => logout.mutate()} aria-label="Đăng xuất" title="Đăng xuất"
        className="grid size-10 place-items-center rounded-md text-chalk-muted transition hover:bg-chalk/[0.08] hover:text-chalk">
        <SignOutIcon size={18} />
      </button>
    </div>
  );

  return (
    <>
      <aside className={`fixed inset-y-0 left-0 z-20 hidden flex-col gap-5 overflow-y-auto bg-board py-5 transition-[width] lg:flex [@media(max-height:760px)]:gap-3 [@media(max-height:760px)]:py-3 ${collapsed ? "w-[72px] px-3" : "w-[264px] px-4"}`}>
        <div className={`flex items-center ${collapsed ? "justify-center" : "justify-between px-1"}`}>
          {!collapsed && <Link href="/"><Wordmark /></Link>}
          <button type="button" onClick={onToggle} aria-expanded={!collapsed} aria-label={collapsed ? "Mở rộng thanh bên" : "Thu gọn thanh bên"} title={collapsed ? "Mở rộng" : "Thu gọn"}
            className="grid size-9 place-items-center rounded-md text-chalk-muted transition hover:bg-chalk/[0.08] hover:text-chalk">
            {collapsed ? <CaretDoubleRightIcon size={18} /> : <CaretDoubleLeftIcon size={18} />}
          </button>
        </div>
        {!collapsed && workspace}
        {navOf(collapsed)}
        {!collapsed && <Board />}
        {collapsed ? (
          <Link href="/profile" title={account.displayName} className="mt-auto grid place-items-center border-t border-chalk/10 pt-4">
            <span className="grid size-9 place-items-center rounded-full bg-accent font-display text-lg font-bold text-accent-ink">
              {account.displayName.trim().split(/\s+/).at(-1)?.charAt(0).toUpperCase()}
            </span>
            <span className="sr-only">{account.displayName}</span>
          </Link>
        ) : user}
      </aside>

      <div className="sticky top-0 z-20 bg-board px-4 lg:hidden">
        <div className="flex h-14 items-center justify-between gap-3">
          <Link href="/"><Wordmark className="text-2xl" /></Link>
          <span className="flex-1 truncate font-display text-lg font-semibold uppercase tracking-wide text-chalk">{usage.data?.workspaceName}</span>
          <button type="button" onClick={() => setOpen(!open)} aria-expanded={open} aria-label={open ? "Đóng menu" : "Mở menu"}
            className="grid size-10 place-items-center rounded-md text-chalk hover:bg-chalk/10">
            {open ? <XIcon size={22} /> : <ListIcon size={22} />}
          </button>
        </div>
        {!open && <BoardStrip />}
        {open && <div className="grid gap-4 pb-5">{nav}<Board compact />{user}</div>}
      </div>
    </>
  );
}
