import type { ButtonHTMLAttributes, InputHTMLAttributes, ReactNode, SelectHTMLAttributes, TextareaHTMLAttributes } from "react";
import { useId } from "react";

/** Primary-button look for links that navigate (e.g. "Thêm sản phẩm"). */
export const buttonLinkClass = "inline-flex h-10 items-center gap-2 whitespace-nowrap rounded-lg bg-primary px-4 text-sm font-semibold text-primary-ink transition hover:bg-primary-hover active:translate-y-px";

/** Shared controls: one accent (chalk yellow, its ink #6f5200 for text on light), labels always above inputs, 8px controls / 12px cards. */
export function Button({ variant = "primary", className = "", ...props }: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: "primary" | "secondary" | "danger" | "ghost" }) {
  const styles = {
    primary: "bg-primary text-primary-ink hover:bg-primary-hover",
    secondary: "border border-line bg-surface text-foreground hover:border-accent/60 hover:bg-surface-2",
    danger: "border border-line bg-surface text-danger hover:bg-danger-soft",
    ghost: "text-muted hover:bg-surface-2 hover:text-foreground",
  }[variant];
  return (
    <button
      className={`inline-flex h-10 items-center justify-center gap-2 whitespace-nowrap rounded-lg px-4 text-sm font-semibold transition duration-200 active:translate-y-px focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-strong disabled:cursor-not-allowed disabled:opacity-50 disabled:active:translate-y-0 ${styles} ${className}`}
      {...props}
    />
  );
}

const control = "h-10 w-full rounded-lg border border-line bg-surface px-3 text-sm text-foreground transition placeholder:text-muted hover:border-foreground/25 focus:border-foreground/50 focus:outline-none focus:ring-4 focus:ring-accent-soft";

export function Field({ label, hint, error, ...props }: InputHTMLAttributes<HTMLInputElement> & { label: string; hint?: string; error?: string }) {
  const id = useId();
  return (
    <div className="grid gap-1.5">
      <label htmlFor={id} className="text-sm font-medium">{label}</label>
      <input id={id} aria-invalid={!!error} aria-describedby={error || hint ? `${id}-help` : undefined} className={control} {...props} />
      {(error || hint) && <p id={`${id}-help`} className={`text-xs ${error ? "text-danger" : "text-muted"}`}>{error ?? hint}</p>}
    </div>
  );
}

export function TextArea({ label, hint, ...props }: TextareaHTMLAttributes<HTMLTextAreaElement> & { label: string; hint?: string }) {
  const id = useId();
  return (
    <div className="grid gap-1.5">
      <label htmlFor={id} className="text-sm font-medium">{label}</label>
      <textarea id={id} aria-describedby={hint ? `${id}-help` : undefined} className={`${control} h-auto min-h-24 py-2 leading-relaxed`} {...props} />
      {hint && <p id={`${id}-help`} className="text-xs text-muted">{hint}</p>}
    </div>
  );
}

export function Select({ label, children, ...props }: SelectHTMLAttributes<HTMLSelectElement> & { label: string; children: ReactNode }) {
  const id = useId();
  return (
    <div className="grid gap-1.5">
      <label htmlFor={id} className="text-sm font-medium">{label}</label>
      <select id={id} className={control} {...props}>{children}</select>
    </div>
  );
}

export function Alert({ children }: { children: ReactNode }) {
  return children ? (
    <p role="alert" className="rounded-lg border border-danger/30 bg-danger-soft px-3 py-2 text-sm text-danger">{children}</p>
  ) : null;
}

/** Page title in the board's condensed voice, optional supporting line and actions aligned to the right. */
export function PageHeader({ title, description, actions, back }: { title: ReactNode; description?: ReactNode; actions?: ReactNode; back?: ReactNode }) {
  return (
    <header className="grid gap-4 border-b border-line pb-6 sm:grid-cols-[1fr_auto] sm:items-end">
      <div>
        {back && <div className="mb-3 text-sm">{back}</div>}
        <h1 className="font-display text-4xl font-semibold leading-none tracking-tight md:text-[2.75rem]">{title}</h1>
        {description && <p className="mt-2 max-w-[65ch] text-sm leading-relaxed text-muted">{description}</p>}
      </div>
      {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
    </header>
  );
}

export function Card({ children, className = "", as: Tag = "section" }: { children: ReactNode; className?: string; as?: "section" | "div" | "article" }) {
  return <Tag className={`rounded-xl border border-line bg-surface p-5 shadow-card ${className}`}>{children}</Tag>;
}

export function SectionTitle({ title, description, action }: { title: string; description?: ReactNode; action?: ReactNode }) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h2 className="text-lg font-semibold tracking-tight">{title}</h2>
        {description && <p className="mt-1 max-w-[70ch] text-sm text-muted">{description}</p>}
      </div>
      {action}
    </div>
  );
}

export function Badge({ tone = "neutral", children }: { tone?: "neutral" | "accent" | "success" | "danger"; children: ReactNode }) {
  const styles = {
    neutral: "bg-surface-2 text-muted ring-line",
    accent: "bg-accent-soft text-accent-strong ring-accent/50",
    success: "bg-success-soft text-success ring-success/25",
    danger: "bg-danger-soft text-danger ring-danger/25",
  }[tone];
  return <span className={`inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset ${styles}`}>{children}</span>;
}

/** Lumen's wordmark: the name in the board's condensed voice, a chalk-yellow full stop. */
export function Wordmark({ className = "" }: { className?: string }) {
  return (
    <span className={`font-display text-[1.7rem] font-bold leading-none tracking-tight text-chalk ${className}`}>
      Lumen<span className="text-accent">.</span>
    </span>
  );
}

export const errorMessage = (e: unknown) => (e instanceof Error ? e.message : e ? "Có lỗi xảy ra" : undefined);
