import { Suspense } from "react";
import { AppShell } from "./app-shell";

// The app is client-rendered behind the session check; Suspense lets dynamic routes read URL data.
export default function AppLayout({ children }: LayoutProps<"/">) {
  return (
    <Suspense fallback={<div className="mx-auto mt-24 h-32 w-full max-w-5xl animate-pulse rounded-lg bg-surface motion-reduce:animate-none" aria-busy="true" />}>
      <AppShell>{children}</AppShell>
    </Suspense>
  );
}
