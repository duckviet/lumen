"use client";

import { useSuggestLocks } from "@/shared/api/generated/api";
import type { Product, Suggestion } from "@/shared/api/generated/model";
import { Alert, Button, errorMessage } from "@/shared/ui/ui";

/** AI draft of subject, locks and scenes. Applying only fills the form; saving stays a human step. */
export function SuggestPanel({ product, onApply }: { product: Product; onApply: (s: Suggestion) => void }) {
  const suggest = useSuggestLocks();
  const s = suggest.data;
  return (
    <div className="grid gap-3">
      <div className="flex flex-wrap items-center gap-3">
        <Button type="button" variant="secondary" disabled={suggest.isPending || product.sources.length === 0} onClick={() => suggest.mutate({ id: product.id })}>
          {suggest.isPending ? "Đang xem ảnh…" : "Gợi ý bằng AI"}
        </Button>
        <span className="text-xs text-muted">
          {product.sources.length === 0 ? "Upload ảnh gốc trước." : "Model đọc ảnh gốc và nháp subject, locks, scene. Bạn xem lại rồi mới lưu."}
        </span>
      </div>
      <Alert>{errorMessage(suggest.error)}</Alert>
      {s && (
        <div className="grid gap-3 rounded-lg border border-accent/60 bg-surface p-4 text-sm">
          {s.warnings.length > 0 && (
            <div role="alert" className="rounded-lg border border-danger/30 bg-danger-soft p-3 text-danger">
              <p className="font-medium">Lưu ý về ảnh gốc</p>
              <ul className="mt-1 list-disc pl-5">{s.warnings.map((w) => <li key={w}>{w}</li>)}</ul>
            </div>
          )}
          <p><span className="text-muted">Chủ thể:</span> {s.subject || "(trống)"}</p>
          <div>
            <p className="text-muted">Locks: <span className="font-medium text-foreground">AI hay đếm sai, hãy tự đếm lại số con trên ảnh gốc trước khi lưu.</span></p>
            <ol className="mt-1 list-decimal pl-5">{s.locks.map((l) => <li key={l}>{l}</li>)}</ol>
          </div>
          <p><span className="text-muted">Scene hợp với góc chụp:</span> {s.scenes.join(", ") || "(không có)"}</p>
          <div className="flex gap-2">
            <Button type="button" onClick={() => { onApply(s); suggest.reset(); }}>Áp dụng vào form</Button>
            <Button type="button" variant="secondary" onClick={() => suggest.reset()}>Bỏ qua</Button>
          </div>
        </div>
      )}
    </div>
  );
}
