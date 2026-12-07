<p align="center">
  <img src="client/public/logo/logo-header.png" alt="LunaPulse" width="360">
</p>

<p align="center">
  Web theo dõi chu kỳ kinh nguyệt và chăm sóc sức khỏe phụ nữ, tối ưu cho người có chu kỳ không đều
</p>

## Chức năng

**Theo dõi chu kỳ**
- Ghi nhận ngày bắt đầu, ngày kết thúc kỳ kinh và xem lại lịch sử.
- Check-in mỗi ngày bằng vài chạm: giấc ngủ, sinh hoạt, lượng kinh, dấu hiệu rụng trứng, thể trạng, thuốc và thực phẩm bổ sung, ghi chú riêng.
- Lịch tháng để thêm, sửa, xóa check-in của ngày cũ; sửa hoặc xóa kỳ kinh bấm nhầm, dự đoán và cảnh báo được tính lại ngay.
- Tổng kết chu kỳ sau mỗi kỳ kinh, xem lại được trong lịch sử.

**Nhắc nhở và cài như ứng dụng**
- Thêm ra màn hình chính điện thoại và mở toàn màn hình (PWA).
- Nhắc check-in buổi tối bằng thông báo đẩy (chọn giờ từ 19:00 đến 21:00), nội dung kín đáo.

**Dự đoán**
- Ngày hành kinh dự kiến kèm biên độ ± và độ tin cậy.
- Tính theo trung bình có trọng số của lịch sử, điều chỉnh theo dấu hiệu rụng trứng.
- Tình trạng khả năng thụ thai trong ngày (chỉ để tham khảo, không dùng để tránh thai).

**Cảnh báo y khoa**
- Lưu ý nhẹ khi một chu kỳ hơi ngắn.
- Cảnh báo đỏ khi chậm kinh, chu kỳ ngắn liên tiếp hoặc quá ngắn, hành kinh kéo dài, ra máu rất nhiều hoặc đau dữ dội.

**Chăm sóc bằng AI**
- Gợi ý nên ăn gì, nên tránh gì, nghỉ ngơi ra sao theo giai đoạn chu kỳ và check-in trong ngày.
- Không gửi cho AI tên, ngày tháng cụ thể hay ghi chú riêng. Khi AI không khả dụng, app dùng gợi ý theo quy tắc.

**Đi khám**
- Bảng tóm tắt các chu kỳ, tần suất dùng thuốc / bổ sung và cảnh báo để đưa bác sĩ xem: in, lưu PDF hoặc tải ảnh.

**Riêng tư**
- Mỗi trình duyệt có nhật ký riêng, không cần tạo tài khoản.
- Tự đặt mã PIN 6 số để khóa app; quên mã thì chỉ có thể xóa nhật ký và làm lại.

**Giao diện**
- Linh vật mèo 3D đổi tâm trạng theo check-in.
- Hướng dẫn sử dụng ngay trong app.

## Công nghệ

| Phần | Công nghệ |
|---|---|
| Giao diện | Next.js (App Router, JavaScript), React, Tailwind CSS, lucide-react |
| 3D | Three.js, React Three Fiber, drei |
| API | Go, chi, pgx |
| Cơ sở dữ liệu | PostgreSQL |
| AI | Google Gemini |
| Thông báo | Web Push (VAPID), Service Worker |
| Hạ tầng backend | Docker, Docker Compose |

> LunaPulse cung cấp thông tin tham khảo, không thay thế tư vấn y khoa.
