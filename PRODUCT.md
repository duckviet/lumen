# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Hai vai, dùng cùng một workspace của một shop:

- **Editor**: nhân viên marketing hoặc bán hàng của shop, không rành kỹ thuật. Thêm sản phẩm, upload ảnh gốc chụp bằng điện thoại, nhập hoặc nhờ AI gợi ý fidelity locks, tạo ảnh nháp rồi Final, tạo banner theo lịch khuyến mãi.
- **Admin**: chủ shop hoặc quản lý. Duyệt ảnh bằng checklist, xuất ảnh, sửa template thương hiệu, đặt provider/model và trần ngân sách, quản lý tài khoản.

Người dùng đầu tiên là Trần Vàng (shop hải sản tươi sống và đông lạnh, TP.HCM), 1-2 người. Thiết bị chính chưa được xác nhận; giao diện đang chạy trên cả máy tính và điện thoại.

## Product Purpose

Lumen tạo ảnh sản phẩm và banner cho shop bán lẻ bằng AI, mà ảnh vẫn trung thực với hàng thật và đúng thương hiệu của shop. Thành công là: shop có bộ ảnh đồng bộ, đẹp, đặt tên chuẩn theo SKU để đưa lên web, và khách nhận đúng món hàng như trong ảnh (đúng số con, màu vỏ, cách đóng gói).

## Positioning

Lumen không phải "gọi API ra ảnh". Cơ chế khác biệt:

- **Fidelity locks** theo từng sản phẩm, kèm ảnh gốc theo từng góc chụp: AI thay nền và ánh sáng nhưng phải giữ số lượng, màu, hoa văn, dây buộc, tư thế.
- **Chữ trên banner vẽ bằng font thật** (overlay), không để AI vẽ chữ, nên tiếng Việt luôn đúng dấu; sửa chữ không tốn tiền tạo ảnh.
- **Template thương hiệu có version** (brand, scene, layout, checklist) dùng chung cho mọi ảnh.
- **Duyệt bắt buộc bằng checklist** trước khi xuất; ảnh render lại thì phải duyệt lại.
- **Kiểm soát chi phí**: nháp rẻ để chỉnh prompt, Final mới tính để duyệt, cache theo nội dung, trần ngân sách tháng.

## Operating Context

- Luồng chính: ảnh gốc → nháp → chỉnh prompt/locks → Final → render (crop, grain, vignette, overlay chữ) → duyệt bằng checklist → xuất lên R2 với tên `{sku}_{scene}_v{n}.webp`.
- Banner gắn với layout theo vị trí hiển thị trên site của shop (hero, slider, ảnh bìa bài viết), có safe zone cho các tỉ lệ crop.
- Ảnh gốc thường là ảnh điện thoại: có thể bị tay che, nền rối, sai góc. Lumen cảnh báo, không tự sửa.
- Ảnh xuất được upload thủ công lên web của shop; chưa có tích hợp đẩy thẳng.

## Capabilities and Constraints

- Web app: Next.js (frontend), Go (backend), Postgres, Cloudflare R2. Mọi dữ liệu theo workspace (đã sẵn sàng multi-tenant ở mức dữ liệu).
- Provider ảnh: OpenAI (gpt-image-2.x), chọn trong Cài đặt; API key chỉ nằm ở server. Gợi ý locks dùng model vision của OpenAI.
- Định dạng ảnh gốc: JPG, PNG, WebP, GIF, TIFF, tối đa 20MB. AVIF/HEIC chưa hỗ trợ.
- Giao diện và nội dung tiếng Việt.
- Chưa quyết: thiết bị chính của từng vai; tích hợp đẩy ảnh thẳng lên shop; đồng bộ danh mục sản phẩm từ shop; mô hình giá và đăng ký cho SaaS.

## Brand Commitments

- **Lumen là thương hiệu riêng.** Giao diện app mang bản sắc Lumen. Trần Vàng là khách hàng (workspace đầu tiên), không phải chủ nhân giao diện.
- **Thương hiệu của shop chỉ nằm trong nội dung**: logo, màu (Trần Vàng: navy #0E243D, vàng #CF9C51), font (Be Vietnam Pro, Playfair Display, Dancing Script) xuất hiện trong ảnh, banner và template của workspace đó.
- Tên "Lumen" là cố định. Logo, giọng văn và bản sắc thị giác của Lumen chưa có, cần thiết kế.

## Evidence on Hand

- Ảnh gốc thật: `legacy/products/cua-thit-ca-mau/source.png`, `legacy/products/tom-su-10-20/source.png` (Trần Vàng).
- Một ảnh Final thật do Lumen tạo và render: `legacy/out/render/tom-su-10-20/topdown/final-v1.webp`.
- Template thương hiệu Trần Vàng: `backend/internal/prompt/default_template.json`; logo Trần Vàng: `legacy/brand/`.
- Không có: khách hàng nào khác ngoài Trần Vàng, testimonial, số liệu hiệu quả, bảng giá. Không được bịa những thứ này.

## Product Principles

1. **Trung thực với hàng thật trước, đẹp sau.** Không tính năng nào được đổi độ trung thực lấy hiệu ứng.
2. **Người không rành kỹ thuật phải tự làm được.** Editor hiểu mỗi bước bằng ngôn ngữ của shop (ảnh gốc, scene, lock), không phải ngôn ngữ của model.
3. **Thương hiệu của shop là nội dung; Lumen là sân khấu.** Khung app nhường chỗ cho ảnh và thương hiệu của từng workspace.
4. **Chi phí luôn hiển thị trước khi bấm.** Không có thao tác tốn tiền nào bất ngờ.
5. **Có con người duyệt trước khi xuất.** Tự động hoá phục vụ người duyệt, không thay thế họ.

## Accessibility & Inclusion

Giao diện tiếng Việt có dấu đầy đủ. Mục tiêu WCAG 2.2 AA (độ tương phản, bàn phím, focus, giảm chuyển động); trang Duyệt ảnh dùng phím tắt nên mọi thao tác phải làm được bằng bàn phím.
