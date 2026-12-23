import type { Template } from "@/shared/api/generated/model";

// Art posters made from any photo: the image model draws the lettering itself, so noText is empty.
// Use through a banner on this template with one reference product holding the photo.
export const posterPreset: Template = {
  brand: "Fine-art editorial poster made from the input photo. Keep the photo's own colours, light, subject, viewpoint and recognisable character; never add unrelated objects.",
  noText: "",
  people: "",
  negative: "garbled or misspelled text, pseudo-English, watermarks, distorted or stretched subject, duplicated subject, floating objects, collage, mockup, frame, cheap digital filter look",
  finish: { grain: 0, vignette: 0 },
  scenes: [],
  layouts: [
    {
      name: "poster_halftone",
      width: 1200,
      height: 1600,
      overlay: false,
      prompt: [
        "Poetic vintage print poster, vertical 3:4, one continuous image.",
        "The top third is clean warm off-white paper negative space holding a short two-line English poem that echoes the photo's mood, in a small understated typewriter font.",
        "Across the centre, one short English word fitting the photo's theme in large uppercase high-contrast serif letters spanning the width, coloured from a colour already in the photo; the poem uses a darker shade of that colour.",
        "The most distinctive subject of the photo rises naturally from the original scene at the bottom, crosses in front of the big letters hiding only some strokes so the word stays legible, and reaches into the off-white space above. Natural proportions, no stretched necks, no floating parts.",
        "Blend photo and paper through the subject's outline, light and halftone density: no rectangular split, no straight seam, no white cutout edges.",
        "Fine dense circular CMYK halftone dots with slight misregistration inside the letters and the photo, dense in shadows and sparse in highlights, like vintage magazine printing; keep the paper area clean.",
        "Upper right: a small thumbnail of the whole original photo, about 16% of the width, uncropped, thin border, labelled ORIGINAL, not overlapping the poem or subject.",
      ].join(" "),
    },
    {
      name: "diptych_fluted",
      width: 1200,
      height: 1600,
      overlay: false,
      prompt: [
        "High-end art diptych poster, vertical 3:4, split exactly in half by one clean straight horizontal line; no frames, borders, tape or collage shadows.",
        "Upper half: the original photo, edge to edge, faithfully preserved with only subtle colour grading and natural background extension.",
        "Lower half: the same scene seen through one sheet of ultra-fine vertical fluted glass covering the whole half, ribs 3-5 times denser than usual, with real transparency, soft highlights, refraction, prismatic colour splitting and vertical wavy shifts.",
        "Around the visual focus (eyes or face, flower centre, key structure) keep the glass about 90% clear so the subject stays recognisable; refraction grows smoothly outward into dense vertical bands of light, with no circular or rectangular mask. The subject never duplicates, fragments or deforms.",
        "Soft commercial lighting, low-contrast cream, beige and light grey tones taken from the photo; no neon or blown highlights.",
        "Subtle typography: a meaningful English title in a thin high-contrast serif plus small simple sans-serif subtitle and numbering, asymmetric, never over the focal point.",
      ].join(" "),
    },
  ],
  checklists: {
    product: [],
    banner: ["Chữ tiếng Anh đúng chính tả, không chữ rác", "Chủ thể giữ đúng như ảnh gốc, không méo", "Đúng khổ 3:4, không viền, không ghép kiểu collage"],
    cover: [],
  },
};
