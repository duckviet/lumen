
import { useEffect, useMemo, useState } from "react";
import { SparkleIcon } from "@phosphor-icons/react";
import { useAnalyzeStyle, useGetStyleOptions } from "@/shared/api/generated/api";
import type { Style, StyleAnalysis, StyleGroup, StyleOption, Template } from "@/shared/api/generated/model";
import { Alert, Button, Field, TextArea, errorMessage } from "@/shared/ui/ui";
import { LightPreview } from "./light-preview";

export const DEFAULT_STYLE: Style = { background: "dark_slate", light: "upper_right", warmth: 0, intensity: 0, mood: "editorial", composition: "", colors: [], accessories: ["kumquat"] };

const SCALES = {
  warmth: ["Lạnh", "Hơi lạnh", "Trung tính", "Hơi ấm", "Ấm vàng"],
  intensity: ["Rất dịu", "Dịu", "Vừa", "Rõ nét", "Gắt, tương phản mạnh"],
};

/** Style chips per group; single groups toggle off when clicked again (empty = say nothing). */
export function StyleTab({ draft, canEdit, onChange, onAnalyzed }: {
  draft: Template; canEdit: boolean; onChange: (t: Template) => void; onAnalyzed: (a: StyleAnalysis) => void;
}) {
  const catalog = useGetStyleOptions();
  const style = draft.style;
  if (!style) {
    return (
      <div className="grid gap-4 rounded-xl border border-dashed border-line p-6">
        <p className="max-w-[65ch] text-sm">Template này viết phong cách bằng prompt tay (xem tab Nâng cao). Chuyển sang chọn bằng setting để đổi nền, ánh sáng, phụ kiện bằng nút bấm; brand kit sẽ viết lại đoạn phong cách thương hiệu.</p>
        {canEdit && <Button className="justify-self-start" onClick={() => onChange({ ...draft, style: DEFAULT_STYLE, brandCustom: false })}>Dùng setting</Button>}
      </div>
    );
  }
  const set = (s: Partial<Style>) => onChange({ ...draft, style: { ...style, ...s } });
  const options = [...(catalog.data?.options ?? []), ...(style.custom ?? [])];
  return (
    <div className="grid gap-8">
      {canEdit && <AiBox style={style} onAnalyzed={onAnalyzed} />}
      <Alert>{errorMessage(catalog.error)}</Alert>
      {draft.brandCustom && <p className="rounded-lg border border-line bg-surface px-4 py-3 text-sm">Đoạn phong cách thương hiệu đang được sửa tay ở tab Nâng cao, nên brand kit không viết lại nó. Setting bên dưới vẫn được thêm vào prompt.</p>}
      {catalog.data?.groups.map((g) => (
        <Group key={g.id} group={g} style={style} canEdit={canEdit} options={options.filter((o) => o.group === g.id)} onChange={set}>
          {g.id === "light" && (
            <div className="grid gap-5 sm:grid-cols-[minmax(0,1fr)_minmax(0,280px)] sm:items-start">
              <div className="grid gap-4">
                {(["warmth", "intensity"] as const).map((k) => (
                  <label key={k} className="grid gap-1.5 text-sm">
                    <span className="flex justify-between"><span className="font-medium">{k === "warmth" ? "Nhiệt độ màu" : "Độ gắt của ánh sáng"}</span><span className="text-muted">{SCALES[k][style[k] + 2]}</span></span>
                    <input type="range" min={-2} max={2} step={1} value={style[k]} disabled={!canEdit} className="accent-[var(--accent)]"
                      onChange={(e) => set({ [k]: Number(e.target.value) })} />
                  </label>
                ))}
              </div>
              <LightPreview light={style.light} warmth={style.warmth} intensity={style.intensity} />
            </div>
          )}
        </Group>
      ))}
    </div>
  );
}

function Group({ group: g, style, options, canEdit, onChange, children }: {
  group: StyleGroup; style: Style; options: StyleOption[]; canEdit: boolean; onChange: (s: Partial<Style>) => void; children?: React.ReactNode;
}) {
  const key = g.id as "background" | "light" | "mood" | "composition" | "colors" | "accessories";
  const picked = (id: string) => (g.multi ? (style[key] as string[]).includes(id) : style[key] === id);
  const toggle = (id: string) => {
    if (!g.multi) return onChange({ [key]: style[key] === id ? "" : id });
    const list = style[key] as string[];
    onChange({ [key]: list.includes(id) ? list.filter((x) => x !== id) : [...list, id] });
  };
  const [adding, setAdding] = useState(false);
  return (
    <fieldset className="grid gap-3">
      <legend className="mb-1 text-sm font-medium">{g.label}<span className="ml-2 font-normal text-muted">{g.multi ? "chọn nhiều" : "chọn một"}</span></legend>
      <div className="flex flex-wrap gap-2">
        {options.map((o) => (
          <button key={o.id} type="button" disabled={!canEdit} aria-pressed={picked(o.id)} title={o.prompt} onClick={() => toggle(o.id)}
            className={`h-9 rounded-full border px-3.5 text-sm transition-colors active:scale-[0.98] motion-reduce:transition-none ${picked(o.id) ? "border-accent bg-accent-soft font-medium text-accent-strong" : "border-line hover:bg-surface"}`}>
            {o.label}{o.ai && <SparkleIcon size={12} weight="fill" className="ml-1 inline text-accent" aria-label="AI đề xuất" />}
          </button>
        ))}
        {canEdit && !adding && <button type="button" onClick={() => setAdding(true)} className="h-9 rounded-full border border-dashed border-line px-3.5 text-sm text-muted hover:bg-surface">Thêm lựa chọn</button>}
      </div>
      {adding && <CustomOption group={g.id} onCancel={() => setAdding(false)} onAdd={(o) => {
        onChange({ custom: [...(style.custom ?? []), o], ...(g.multi ? { [key]: [...(style[key] as string[]), o.id] } : { [key]: o.id }) });
        setAdding(false);
      }} />}
      {children}
    </fieldset>
  );
}

function CustomOption({ group, onAdd, onCancel }: { group: string; onAdd: (o: StyleOption) => void; onCancel: () => void }) {
  const [label, setLabel] = useState("");
  const [prompt, setPrompt] = useState("");
  return (
    <div className="grid gap-3 rounded-lg border border-line bg-surface p-4 sm:grid-cols-[200px_1fr_auto] sm:items-end">
      <Field label="Tên hiển thị" value={label} onChange={(e) => setLabel(e.target.value)} placeholder="Ví dụ: Nền đá xanh rêu" />
      <Field label="Mô tả cho AI (tiếng Anh)" value={prompt} onChange={(e) => setPrompt(e.target.value)} placeholder="Ví dụ: Mossy green stone surface with light moisture." />
      <div className="flex gap-2">
        <Button type="button" disabled={!label.trim() || !prompt.trim()} onClick={() => onAdd({ group, id: `custom_${Date.now().toString(36)}`, label: label.trim(), prompt: prompt.trim() })}>Thêm</Button>
        <Button type="button" variant="ghost" onClick={onCancel}>Huỷ</Button>
      </div>
    </div>
  );
}

/** Reference image or description in, style settings out. Nothing is saved until "Lưu version". */
function AiBox({ style, onAnalyzed }: { style: Style; onAnalyzed: (a: StyleAnalysis) => void }) {
  const [file, setFile] = useState<File | null>(null);
  const [description, setDescription] = useState("");
  const analyze = useAnalyzeStyle({ mutation: { onSuccess: onAnalyzed } });
  const src = useMemo(() => (file ? URL.createObjectURL(file) : ""), [file]);
  useEffect(() => () => { if (src) URL.revokeObjectURL(src); }, [src]);
  return (
    <section className="grid gap-4 rounded-xl border border-line bg-surface p-5 shadow-card">
      <div>
        <h3 className="flex items-center gap-2 font-semibold"><SparkleIcon size={18} weight="duotone" className="text-accent" />Điền setting bằng AI</h3>
        <p className="mt-1 max-w-[65ch] text-sm text-muted">Tải ảnh mẫu bạn thích hoặc mô tả phong cách. AI chỉ lấy phong cách (nền, ánh sáng, màu, phụ kiện), không lấy hải sản, logo hay chữ trong ảnh. Đặc điểm sản phẩm vẫn theo locks.</p>
      </div>
      <div className="grid gap-4 md:grid-cols-2 md:items-start">
        <label className="grid gap-1.5 text-sm">
          <span className="font-medium">Ảnh mẫu</span>
          <input type="file" accept="image/*" onChange={(e) => setFile(e.target.files?.[0] ?? null)}
            className="text-sm file:mr-3 file:h-9 file:rounded-lg file:border file:border-line file:bg-background file:px-3 file:text-sm" />
          {src && <img src={src} alt="Ảnh mẫu đã chọn" className="mt-1 max-h-40 w-fit rounded-lg border border-line object-contain" />}
        </label>
        <TextArea label="Mô tả" rows={4} maxLength={1000} value={description} onChange={(e) => setDescription(e.target.value)}
          placeholder="Ví dụ: Tết, đỏ và vàng, sang trọng, có hoa mai, nền gỗ tối" />
      </div>
      <Alert>{errorMessage(analyze.error)}</Alert>
      {analyze.data && <p role="status" className="text-sm">Đã điền setting: {analyze.data.summary} Lựa chọn có dấu <SparkleIcon size={12} weight="fill" className="inline text-accent" /> là AI mới đề xuất. Xem lại rồi tạo ảnh minh hoạ để thử.</p>}
      <Button type="button" className="justify-self-start" disabled={analyze.isPending || (!file && !description.trim())}
        onClick={() => analyze.mutate({ data: { ...(file ? { image: file } : {}), description: description.trim(), custom: JSON.stringify(style.custom ?? []) } })}>
        {analyze.isPending ? "Đang phân tích…" : "Phân tích"}
      </Button>
    </section>
  );
}
