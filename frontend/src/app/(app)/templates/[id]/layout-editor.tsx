import { useEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from "react";
import { useOverlaySample } from "@/shared/api/generated/api";
import type { Box, Layout } from "@/shared/api/generated/model";
import { Alert, Button, Field, TextArea, errorMessage } from "@/shared/ui/ui";

const DEFAULT_ZONE: Box = { x: 6, y: 12, w: 42, h: 76 };
const MIN = 8; // smallest zone side, percent
const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));
const round = (v: number) => Math.round(v * 10) / 10;

/** The part of the layout still shown at each crop ratio, as a percent box (same math as overlay.SafeZone). */
function crops(l: Layout) {
  const r = l.width / l.height;
  return (l.alsoShownAt ?? []).map(([aw, ah]) => {
    const a = aw / ah, fw = a < r ? a / r : 1, fh = a < r ? 1 : r / a;
    return { ratio: `${aw}:${ah}`, box: { x: (1 - fw) * 50, y: (1 - fh) * 50, w: fw * 100, h: fh * 100 } };
  });
}
const inside = (z: Box, b: Box) => z.x >= b.x - 0.05 && z.y >= b.y - 0.05 && z.x + z.w <= b.x + b.w + 0.05 && z.y + z.h <= b.y + b.h + 0.05;

/**
 * One banner layout: size, crops, prompt, and the text zone dragged on a correctly proportioned frame.
 * The frame shows the real overlay (fonts, scrim, logo, button) drawn by the server on a plain background: free.
 */
export function LayoutEditor({ layout: l, brandKitId, canEdit, onChange, onRemove }: {
  layout: Layout; brandKitId: string | null; canEdit: boolean; onChange: (l: Layout) => void; onRemove: () => void;
}) {
  const zone = l.textZone ?? DEFAULT_ZONE;
  const cropList = crops(l);
  const outside = l.overlay ? cropList.filter((c) => !inside(zone, c.box)) : [];
  const [showCrops, setShowCrops] = useState(true);
  const cropsText = (l.alsoShownAt ?? []).map((r) => r.join(":")).join(", ");
  const num = (v: string) => Number(v) || 0;
  const setZone = (z: Box) => onChange({ ...l, textZone: { x: round(z.x), y: round(z.y), w: round(z.w), h: round(z.h) } });

  const frame = useRef<HTMLDivElement>(null);
  const drag = useRef<{ mode: "move" | "resize"; x: number; y: number; z: Box } | null>(null);
  const start = (mode: "move" | "resize") => (e: PointerEvent<HTMLElement>) => {
    if (!canEdit) return;
    e.stopPropagation();
    e.currentTarget.setPointerCapture(e.pointerId);
    drag.current = { mode, x: e.clientX, y: e.clientY, z: zone };
  };
  const move = (e: PointerEvent<HTMLElement>) => {
    const d = drag.current, r = frame.current?.getBoundingClientRect();
    if (!d || !r) return;
    const dx = ((e.clientX - d.x) / r.width) * 100, dy = ((e.clientY - d.y) / r.height) * 100;
    setZone(d.mode === "move"
      ? { ...d.z, x: clamp(d.z.x + dx, 0, 100 - d.z.w), y: clamp(d.z.y + dy, 0, 100 - d.z.h) }
      : { ...d.z, w: clamp(d.z.w + dx, MIN, 100 - d.z.x), h: clamp(d.z.h + dy, MIN, 100 - d.z.y) });
  };
  const end = () => { drag.current = null; };
  // Arrows move the zone by 1%, Shift+arrows resize it.
  const key = (e: KeyboardEvent) => {
    const step = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[e.key];
    if (!step || !canEdit) return;
    e.preventDefault();
    const [dx, dy] = step;
    setZone(e.shiftKey
      ? { ...zone, w: clamp(zone.w + dx, MIN, 100 - zone.x), h: clamp(zone.h + dy, MIN, 100 - zone.y) }
      : { ...zone, x: clamp(zone.x + dx, 0, 100 - zone.w), y: clamp(zone.y + dy, 0, 100 - zone.h) });
  };

  const sample = useOverlaySample();
  const [src, setSrc] = useState("");
  const sampleKey = JSON.stringify([l.width, l.height, l.alsoShownAt, zone, brandKitId]);
  useEffect(() => {
    if (!l.overlay || !(l.width >= 64 && l.height >= 64)) return;
    const t = setTimeout(() => sample.mutate(
      { data: { layout: { ...l, name: l.name || "mau", textZone: zone }, ...(brandKitId ? { brandKitId } : {}) } },
      { onSuccess: (blob) => setSrc((old) => { if (old) URL.revokeObjectURL(old); return URL.createObjectURL(blob); }) },
    ), 450);
    return () => clearTimeout(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- sampleKey covers what the drawing depends on
  }, [sampleKey, l.overlay]);
  useEffect(() => () => { if (src) URL.revokeObjectURL(src); }, [src]);

  return (
    <div className="grid gap-5 rounded-xl border border-line bg-surface p-5">
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4 lg:items-start">
        <Field label="Tên" value={l.name} placeholder="Ví dụ: hero_main" onChange={(e) => onChange({ ...l, name: e.target.value })} />
        <Field label="Rộng (px)" type="number" value={l.width} onChange={(e) => onChange({ ...l, width: num(e.target.value) })} />
        <Field label="Cao (px)" type="number" value={l.height} onChange={(e) => onChange({ ...l, height: num(e.target.value) })} />
        <Field key={cropsText} label="Site cũng crop thành" defaultValue={cropsText} placeholder="Ví dụ: 21:9, 1:1" hint="Tỉ lệ khác mà site hiển thị"
          onBlur={(e) => onChange({ ...l, alsoShownAt: e.target.value.split(",").map((r) => r.split(":").map(Number)).filter((r) => r.length === 2 && r[0] > 0 && r[1] > 0) })} />
      </div>
      <div className="flex flex-wrap items-center gap-x-6 gap-y-2 text-sm">
        <label className="flex items-center gap-2">
          <input type="checkbox" checked={l.overlay} className="accent-[var(--accent)]"
            onChange={(e) => onChange({ ...l, overlay: e.target.checked, textZone: e.target.checked ? zone : undefined })} />
          Có chữ và logo đè lên ảnh
        </label>
        {cropList.length > 0 && (
          <label className="flex items-center gap-2">
            <input type="checkbox" checked={showCrops} className="accent-[var(--accent)]" onChange={(e) => setShowCrops(e.target.checked)} />
            Hiện vùng còn thấy khi crop
          </label>
        )}
      </div>

      {l.width > 0 && l.height > 0 && (
        <figure className="grid gap-2">
          <div ref={frame} className="relative touch-none select-none overflow-hidden rounded-lg border border-line bg-[#5b6b78]" style={{ aspectRatio: `${l.width} / ${l.height}` }}>
            {l.overlay && src && <img src={src} alt="Mẫu chữ, logo và nút vẽ bằng font thật" className={`absolute inset-0 h-full w-full ${sample.isPending ? "opacity-70" : ""}`} />}
            {showCrops && cropList.map((c) => (
              <span key={c.ratio} className="pointer-events-none absolute border border-dashed border-white/90"
                style={{ left: `${c.box.x}%`, top: `${c.box.y}%`, width: `${c.box.w}%`, height: `${c.box.h}%` }}>
                <span className="absolute right-1 top-1 rounded bg-black/55 px-1.5 text-[11px] text-white">{c.ratio}</span>
              </span>
            ))}
            {l.overlay && (
              <div role="slider" tabIndex={canEdit ? 0 : -1} aria-label="Vùng chữ: kéo để di chuyển, kéo góc để đổi cỡ, phím mũi tên để chỉnh"
                aria-valuetext={`trái ${zone.x}%, trên ${zone.y}%, rộng ${zone.w}%, cao ${zone.h}%`}
                onPointerDown={start("move")} onPointerMove={move} onPointerUp={end} onPointerCancel={end} onKeyDown={key}
                className={`absolute rounded-sm border-2 outline-none focus-visible:ring-2 focus-visible:ring-white ${outside.length ? "border-danger" : "border-accent"} ${canEdit ? "cursor-move" : ""}`}
                style={{ left: `${zone.x}%`, top: `${zone.y}%`, width: `${zone.w}%`, height: `${zone.h}%` }}>
                {canEdit && <span onPointerDown={start("resize")} onPointerMove={move} onPointerUp={end} onPointerCancel={end}
                  className={`absolute -bottom-1.5 -right-1.5 size-3.5 cursor-nwse-resize rounded-sm border-2 border-white ${outside.length ? "bg-danger" : "bg-accent"}`} />}
              </div>
            )}
          </div>
          <figcaption className="text-xs text-muted">
            {l.width}×{l.height}. {l.overlay ? "Khung viền là vùng chữ: kéo để di chuyển, kéo góc dưới phải để đổi cỡ. Chữ mẫu vẽ bằng font và màu thật của brand kit, không tốn tiền." : "Layout này không có chữ."}
            {showCrops && cropList.length > 0 && " Nét đứt: phần còn thấy khi site crop."}
          </figcaption>
          <Alert>{errorMessage(sample.error)}</Alert>
          {outside.length > 0 && (
            <p role="alert" className="rounded-lg border border-danger/40 bg-danger/10 px-3 py-2 text-sm text-danger">
              Vùng chữ lấn ra ngoài phần còn thấy khi crop {outside.map((c) => c.ratio).join(", ")}. Khi render, chữ bị dồn vào phần giao nên sẽ nhỏ hơn; kéo vùng chữ vào trong nét đứt.
            </p>
          )}
        </figure>
      )}

      <TextArea label="Prompt" rows={3} value={l.prompt} onChange={(e) => onChange({ ...l, prompt: e.target.value })}
        hint="Mô tả bố cục cho AI bằng tiếng Anh: chừa phần tối ở đâu để đặt chữ, sản phẩm nằm ở đâu." />
      {canEdit && <Button type="button" variant="ghost" className="justify-self-start text-danger"
        onClick={() => { if (confirm(`Xoá layout "${l.name || "chưa đặt tên"}"? Banner đang dùng layout này sẽ phải chọn layout khác.`)) onRemove(); }}>Xoá layout</Button>}
    </div>
  );
}
