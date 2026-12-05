# Đặc tả: Template Studio (brand kit, nhiều template, tạo template bằng AI)

Trạng thái: đề xuất, chưa làm. Ngày: 2026-12-05.
Nguồn: đánh giá trang Template trên bản deploy thật, và trao đổi về ý tưởng "tạo template bằng AI" và "brand tokens".

## 1. Vấn đề

Trang Template hiện là một form cấu hình kỹ thuật: cao khoảng 4.500px, 54 ô nhập, prompt tiếng Anh, vùng chữ nhập bằng %, không có ảnh minh hoạ. Cụ thể:

- Mỗi shop chỉ có **một** template. Không tạo được bộ thứ hai (Tết, hàng đông lạnh, nền trắng cho sàn).
- Không nhìn được template sẽ ra ảnh thế nào trước khi tốn tiền tạo ảnh sản phẩm.
- "Xem trước prompt" nằm cuối trang: sửa phía trên thì không thấy kết quả.
- Nút "Xoá" đỏ lặp ở từng scene và layout.
- Logo, màu và font trên banner viết cứng trong code, shop không tự đổi được.

## 2. Hiện trạng trong code (những gì đặc tả này dựa vào)

| Thứ | Ở đâu | Ghi chú |
|---|---|---|
| Template | `prompt.Template` (`backend/internal/prompt/prompt.go`) | brand, noText, people, negative, finish (grain, vignette), scenes[], layouts[], checklists |
| Lưu template | bảng `template_versions` (workspace_id, version, body jsonb, note) | **Một chuỗi version cho cả workspace.** Không có `template_id`. |
| Template đang dùng | `imagegen.LoadTemplate` lấy version cao nhất, chưa lưu thì dùng `default_template.json` | |
| Ảnh ghi template nào | `generations.template_version` (int) | Không biết template nào nếu có nhiều template |
| Render cũ hay mới | `imagegen.TargetFor` so `render_finish` với template **hiện tại** | Sẽ sai khi mỗi sản phẩm dùng template khác nhau |
| Chủ của ảnh | `generations`: CHECK đúng một trong `product_id`, `banner_id` | Ảnh xem thử của template không có chỗ lưu |
| Chữ và logo banner | `internal/overlay/overlay.go`: màu navy, gold, font Be Vietnam Pro, Playfair, Dancing Script, logo `brand-name.png`, **viết cứng** | Brand kit phải tham số hoá phần này |
| AI đọc ảnh | `internal/suggest` (OpenAI vision, JSON schema strict) | Dùng lại được để đọc ảnh mẫu template |
| Xem trước layout | `LayoutPreview` trong `banners/banner-form.tsx` | Dùng lại cho trang Template |
| Form lúc tạo ảnh | `generations.inputs` (jsonb), modal xem ảnh | Mở rộng để lưu setting template |

## 3. Mô hình: ba lớp

```
Brand kit (dùng chung) -> Template (từng phong cách) -> Ảnh (sản phẩm + locks)
```

**Thứ tự ưu tiên khi ghép prompt:** locks sản phẩm > điều khoá của brand kit > setting template > chỉnh riêng từng ảnh.
Đặc điểm sản phẩm (số con, màu vỏ, dây buộc) **không bao giờ** lấy từ ảnh mẫu template. Ảnh mẫu chỉ quyết định phong cách.

### 3.1 Brand kit

Một workspace có thể có nhiều brand kit (ví dụ một shop có hai thương hiệu), mỗi kit có version.

| Token | Ví dụ Trần Vàng | Áp dụng bằng | Chính xác? |
|---|---|---|---|
| Màu chính, màu nhấn, màu chữ | navy `#0E243D`, gold `#CF9C51`, gold-light `#EBD0A0` | overlay vẽ trực tiếp; ảnh AI qua prompt | Chữ, nút, logo: chính xác. Ảnh AI: gần đúng |
| Logo | bản sáng, bản tối (PNG/SVG) | overlay chèn file thật | Chính xác |
| Font | tiêu đề, chữ thường, chữ viết tay (TTF có đủ dấu tiếng Việt) | overlay | Chính xác |
| Nút CTA | màu nền, màu chữ, bo góc | overlay | Chính xác |
| Chất liệu, ánh sáng, cảm giác | đá tối, đá bào, điện ảnh | đoạn prompt "brand" | Gần đúng |
| Điều cấm | hoạt hình, màu gắt | negative | Gần đúng |
| Khoá | danh sách token template không được đổi (mặc định: logo, font) | | |

### 3.2 Template

Template kế thừa một brand kit và chỉ lưu phần khác biệt:

- `style`: setting có cấu trúc (mục 3.3), **sinh ra** prompt.
- `scenes[]`, `layouts[]`, `checklists`, `finish`: như hiện nay.
- `overrides`: prompt sửa tay. Có thì báo "đã tuỳ chỉnh" và có nút khôi phục từ setting.
- `cover`: ảnh đại diện (lấy từ một ảnh xem thử).
- `tags`: loại (sản phẩm, banner), nhóm hàng, dịp (Tết, Giáng sinh).

### 3.3 Setting có cấu trúc (thay cho prompt tiếng Anh)

| Nhóm | Kiểu chọn | Ví dụ lựa chọn |
|---|---|---|
| Nền | chọn một | đá tối, gỗ, trắng, đá bào |
| Ánh sáng | chọn một + 2 thanh kéo | hướng (trên phải, trên, bên), ấm-lạnh, mạnh-dịu |
| Cảm giác | chọn một | sang, tươi, gần gũi, lễ hội |
| Phụ kiện | chọn nhiều | chanh, tắc, lá chuối, đĩa sứ, lưới |
| Màu bổ sung | chọn nhiều, từ palette brand + thêm | đỏ Tết |
| Bố cục | chọn một | sản phẩm giữa, lệch phải chừa chữ trái |

Mỗi lựa chọn có sẵn một câu prompt tiếng Anh. Shop được tự thêm lựa chọn. Prompt cuối = ghép các câu theo thứ tự cố định, nên cùng setting luôn ra cùng prompt và cache ảnh vẫn đúng.

## 4. Dữ liệu (migration)

```sql
-- Brand kit
CREATE TABLE brand_kits (id uuid PK, workspace_id uuid, name text, archived bool, created_at);
CREATE TABLE brand_kit_versions (id uuid PK, brand_kit_id uuid, version int, body jsonb, note text, author_id, created_at,
                                 UNIQUE (brand_kit_id, version));
-- Font và logo: file trong R2, body jsonb giữ key + sha256.

-- Nhiều template
CREATE TABLE templates (id uuid PK, workspace_id uuid, name text, brand_kit_id uuid, tags text[],
                        cover_key text, archived bool, created_at);
ALTER TABLE template_versions ADD COLUMN template_id uuid REFERENCES templates (id);
-- Backfill: mỗi workspace tạo template "Mặc định", gán mọi version hiện có vào nó; rồi SET NOT NULL,
-- đổi UNIQUE (workspace_id, version) thành UNIQUE (template_id, version).
ALTER TABLE workspace_settings ADD COLUMN default_template_id uuid;

-- Sản phẩm và banner chọn template (NULL = template mặc định của workspace)
ALTER TABLE products ADD COLUMN template_id uuid;
ALTER TABLE banners  ADD COLUMN template_id uuid;

-- Ảnh ghi đúng template đã dùng
ALTER TABLE generations ADD COLUMN template_id uuid;   -- backfill = "Mặc định"

-- Ảnh xem thử template: thêm loại chủ thứ ba
ALTER TABLE generations ADD COLUMN preview_template_id uuid REFERENCES templates (id);
-- CHECK: đúng một trong product_id, banner_id, preview_template_id.
```

Sửa code đi kèm:
- `LoadTemplate(ws)` thành `LoadTemplate(templateID)`, lấy template theo sản phẩm hoặc banner, rơi về mặc định.
- `TargetFor` và cờ `renderStale` so với template **của ảnh đó**, không phải template hiện tại của workspace.
- `CacheKey` đã gồm prompt, nên đổi template thì ảnh mới tự khác key. Không cần đổi.
- Ảnh xem thử (`preview_template_id`) không vào trang Duyệt ảnh và không được xuất ra shop: luôn gắn nhãn "Minh hoạ".

## 5. API (thêm vào `openapi.yaml`, sinh lại client bằng orval)

| Method | Path | Việc |
|---|---|---|
| GET/POST | `/brand-kits` | danh sách, tạo |
| GET/PUT | `/brand-kits/{id}` | xem, lưu version mới |
| POST | `/brand-kits/{id}/assets` | upload logo, font (kiểm tra TTF đủ glyph tiếng Việt) |
| GET/POST | `/templates` | thư viện (lọc theo tag), tạo mới (trống, nhân bản, từ AI) |
| GET/PUT | `/templates/{id}` | xem, lưu version mới |
| POST | `/templates/{id}/duplicate` | nhân bản |
| POST | `/templates/{id}/default` | đặt làm mặc định |
| POST | `/templates/analyze` | AI đọc ảnh mẫu **hoặc** mô tả tiếng Việt, trả về `style` (không tạo ảnh) |
| POST | `/templates/{id}/previews/estimate` | ước tính giá xem thử |
| POST | `/templates/{id}/previews` | tạo ảnh xem thử: `{ draftBody, productId, scenes, variants }` |
| GET | `/templates/{id}/previews` | lịch sử ảnh xem thử, mỗi ảnh kèm `inputs` = setting đã tạo ra nó |

`previews` dùng lại `planGeneration`: ngân sách, cache, worker và render y như ảnh sản phẩm. Chỉ khác chủ của ảnh.

## 6. Màn hình

### 6.1 Thư viện template (`/templates`)
- Lưới thẻ: ảnh đại diện, tên, nhãn "Đang dùng", số sản phẩm và banner đang dùng.
- Lọc: loại, nhóm hàng, dịp.
- Nút: "Tạo mới", "Nhân bản", "Tạo bằng AI".

### 6.2 Trình sửa template (`/templates/{id}`)
- Chia tab: **Phong cách** | **Góc chụp** | **Bố cục banner** | **Checklist** | **Nâng cao**.
- Hai cột từ xl trở lên (cùng kiểu trang sản phẩm): trái chỉnh, phải xem trước và **dính khi cuộn** (ảnh xem thử, prompt). Dưới xl thì có nút "Xem trước".
- **Bố cục banner:** khung đúng tỉ lệ, kéo thả và kéo giãn vùng chữ, bật tắt đường crop (ví dụ 21:9), báo đỏ khi vùng chữ ra ngoài vùng crop, xem thử chữ mẫu vẽ bằng overlay thật (render miễn phí).
- **Nâng cao:** prompt sửa tay, negative, grain, vignette, đều thu gọn.
- "Xoá" scene hoặc layout: chuyển vào menu "...", hỏi xác nhận, và báo số sản phẩm hoặc banner đang dùng.

### 6.3 Tạo bằng AI (vòng lặp)

```
Upload ảnh mẫu --> AI đọc ảnh ---+
                                 +--> Setting --> [bấm] Tạo ảnh xem thử (có giá)
Mô tả tiếng Việt --> AI tách ----+       ^                     |
                                         +---- Chỉnh setting <--+
                                                               |
                                                    Ưng: Lưu thành template mới
```

- Ba cột: trái là ảnh mẫu hoặc ô mô tả; giữa là setting (nút chọn, thanh kéo); phải là ảnh xem thử, lịch sử, so sánh.
- Ảnh xem thử dùng **ảnh gốc và locks của một sản phẩm thật** (chọn được), để thấy hàng thật nằm trong phong cách mới.
- Đổi setting **không** tự tạo ảnh. Chỉ tạo khi bấm, và nút luôn hiện giá.
- Bấm một ảnh trong lịch sử thì quay về setting đã tạo ra nó (dùng lại modal và `inputs`).
- Lưu tạo template **mới** (hoặc version mới), không ghi đè template đang dùng.

### 6.4 Brand kit (`/brand`)
- Màu (ô chọn màu và mã hex), logo sáng và tối, 3 font, kiểu nút, chất liệu, điều cấm, danh sách token khoá.
- Xem trước: một banner mẫu render bằng overlay với token đang sửa (miễn phí, không gọi AI).
- Lưu thì báo trước template nào bị ảnh hưởng. Ảnh đã duyệt giữ nguyên.

## 7. AI

| Việc | Model | Đầu vào | Đầu ra |
|---|---|---|---|
| Đọc ảnh mẫu | vision, như `suggest` | ảnh mẫu + danh sách lựa chọn hiện có | `style` (JSON schema strict, chỉ được chọn trong danh sách hoặc đề xuất lựa chọn mới có gắn cờ) |
| Tách mô tả | text | mô tả tiếng Việt + danh sách lựa chọn | `style` như trên |
| Ảnh xem thử | provider ảnh hiện có | prompt ghép từ brand + style + locks sản phẩm | ảnh Nháp |

Quy tắc cho prompt đọc ảnh mẫu: chỉ rút phong cách (nền, ánh sáng, màu, phụ kiện, bố cục). Không chép logo, chữ hay bố cục y nguyên của ảnh người khác. Không suy ra đặc điểm sản phẩm.

## 8. Chi phí và chặn rủi ro

| Rủi ro | Cách chặn |
|---|---|
| Bấm tạo nhiều, tốn tiền | Mặc định 1 ảnh Nháp mỗi phương án. Hiện "N ảnh, khoảng $X" trước khi bấm. Dùng chung trần ngân sách tháng. Nếu cần, thêm trần theo ngày. |
| Chọn nhiều tổ hợp | Ví dụ 3 nền × 2 ánh sáng × 3 góc là 18 ảnh. Báo số ảnh và giá, chặn quá 12 ảnh mỗi lần. |
| Ảnh mẫu đẹp nhưng hàng thật khác | Luôn xem thử bằng sản phẩm thật. Ảnh xem thử gắn nhãn "Minh hoạ", không vào Duyệt ảnh. |
| Chữ tiếng Việt méo | AI chỉ vẽ nền. Chữ và logo do overlay vẽ bằng font thật (đã có). |
| Template làm lệch thương hiệu | Token khoá của brand kit, template không ghi đè được. |
| Sửa brand làm hỏng ảnh cũ | Brand và template đều có version. Ảnh ghi `template_id` và version, render lại theo đúng version đó. |

Giá tham khảo (ảnh Nháp của shop, khoảng $0.015 đến $0.019 mỗi ảnh): 3 phương án là khoảng $0.05-0.06; thêm 1 banner mỗi phương án là khoảng $0.09-0.11. Giá thật tuỳ model và kích thước.

## 9. Thứ tự làm

Mỗi giai đoạn deploy được riêng.

**Giai đoạn 1: trang Template dễ dùng (không đổi schema)**
- Chia tab, bố cục 2 cột, phần xem trước dính khi cuộn.
- Bố cục banner: dùng lại `LayoutPreview`, thêm kéo thả vùng chữ, bật tắt crop, cảnh báo tràn.
- Xem thử chữ trên layout bằng overlay thật: thêm endpoint render miễn phí, ảnh nền trơn.
- Gom "Nâng cao". "Xoá" có xác nhận.
- Nghiệm thu: sửa vùng chữ bằng kéo thả, thấy ngay khung, crop và chữ mẫu; không cần cuộn quá một màn hình để thấy xem trước.

**Giai đoạn 2: nhiều template**
- Migration mục 4 (trừ brand kit), backfill "Mặc định".
- Thư viện, tạo trống, nhân bản, đặt mặc định, chọn template cho sản phẩm và banner.
- Sửa `LoadTemplate`, `TargetFor`, `renderStale` theo template của từng ảnh.
- Nghiệm thu: hai sản phẩm dùng hai template khác nhau; render lại không đánh dấu nhầm "render cũ".

**Giai đoạn 3: setting có cấu trúc và ảnh xem thử**
- `style` sinh prompt, có chế độ "đã tuỳ chỉnh".
- `preview_template_id`, endpoint previews, lịch sử bấm để quay lại setting.
- Ảnh đại diện template lấy từ ảnh xem thử.

**Giai đoạn 4: tạo template bằng AI**
- `/templates/analyze` cho ảnh mẫu và mô tả. Màn hình vòng lặp ở mục 6.3.

**Giai đoạn 5: brand kit**
- Bảng brand kit, upload logo và font, tham số hoá `overlay.go` (màu, font, logo, nút đọc từ kit thay vì viết cứng).
- Token khoá, cảnh báo ảnh hưởng.

Lý do thứ tự: giai đoạn 1 nhẹ, dùng lại code có sẵn và giải quyết ngay nỗi đau "không trực quan". Giai đoạn 2 là nền dữ liệu cho mọi thứ sau. Brand kit để cuối vì phải sửa overlay và kiểm tra lại toàn bộ render banner.

## 10. Câu hỏi còn mở

1. Một workspace có cần nhiều brand kit, hay một kit là đủ cho giai đoạn đầu?
2. Ảnh xem thử có tính vào trần ngân sách tháng chung, hay có trần riêng?
3. Template gắn theo sản phẩm, hay chọn lúc bấm tạo ảnh (một sản phẩm thử nhiều template)? Đặc tả này chọn: mặc định theo sản phẩm, cho đổi lúc tạo ảnh.
4. Font shop tự upload: có cần kiểm tra giấy phép, hay chỉ cho chọn từ danh sách font có sẵn?
