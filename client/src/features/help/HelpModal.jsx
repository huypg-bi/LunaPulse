'use client';

import { CalendarDays, ClipboardCheck, Gauge, History, Lock, Sparkles, Stethoscope, TriangleAlert } from 'lucide-react';
import Popup from '@/shared/ui/Popup';

const SECTIONS = [
  {
    icon: CalendarDays,
    title: 'Bắt đầu',
    points: [
      'Bấm “Dâu tới rồi” và chọn ngày đầu của mùa dâu gần nhất bạn nhớ. Dự đoán và gợi ý hiện ra từ đó.',
      'Khi đèn đỏ tắt, bấm “Hết mùa dâu”.',
    ],
  },
  {
    icon: ClipboardCheck,
    title: 'Ghi nhận mỗi ngày',
    points: [
      'Bấm “Ghi nhận hôm nay”, chạm chọn giấc ngủ, tình hình mùa dâu, tín hiệu mùa hoa nở và thể trạng.',
      'Có tín hiệu hoa nở (nhất là dịch nhầy trong / dai) thì ngày dự kiến có thể được tính lại.',
      'Có uống thuốc hay bổ sung thì chạm “Đã uống thuốc / bổ sung”.',
    ],
  },
  {
    icon: History,
    title: 'Sửa ngày cũ và nhắc nhở',
    points: [
      'Bấm “Lịch” rồi chạm một ngày để thêm, sửa hoặc xóa ghi nhận.',
      'Bấm nút bút chì trong “Nhật ký mùa dâu” để sửa ngày hoặc xóa mùa dâu bấm nhầm.',
      'Bấm nút chuông để mèo nhắc check-in buổi tối (từ 19:00 đến 21:00). Trên iPhone cần thêm app ra màn hình chính trước.',
      'Sau khi hết mùa dâu, thẻ tổng kết hiện trong 5 ngày; xem lại bằng nút biểu đồ trong nhật ký.',
    ],
  },
  {
    icon: Gauge,
    title: 'Đọc dự đoán',
    points: [
      'Số ± là khoảng ngày có thể xê dịch, phần trăm là độ tin cậy. Ghi càng nhiều chu kỳ càng sát.',
      'Mùa hoa nở là những ngày rụng trứng. “Vùng vàng” là dễ thụ thai, “Vùng xanh” là khả năng thấp hơn.',
      'Chỉ để tham khảo, không dùng để tránh thai.',
    ],
  },
  {
    icon: Sparkles,
    title: 'Dùng AI như thế nào',
    points: [
      'Bạn không cần gõ câu hỏi. Mục “Gợi ý chăm sóc hôm nay” tự gợi ý nên ăn gì, tránh gì, nghỉ ra sao.',
      'Check-in càng đầy đủ, gợi ý càng sát với hôm nay của bạn.',
      'Nhãn “AI Gemini” là do AI viết. “Gợi ý theo quy tắc” là gợi ý có sẵn, dùng khi AI bận hoặc chưa bật.',
      'AI chỉ nhận giai đoạn và ngày chu kỳ, các mục bạn chọn và số liệu xu hướng. Không nhận tên, ngày tháng hay ghi chú riêng.',
      'AI không đoán ngày dâu tới và không đưa ra cảnh báo y khoa: hai việc đó dùng công thức và quy tắc cố định.',
    ],
  },
  {
    icon: TriangleAlert,
    title: 'Hiểu cảnh báo',
    points: [
      'Thẻ vàng: nên theo dõi thêm.',
      'Cảnh báo đỏ: nên đi khám. Trường hợp khẩn cấp gọi 115.',
    ],
  },
  {
    icon: Stethoscope,
    title: 'Khi đi khám',
    points: ['Bấm nút ống nghe để xem bảng tóm tắt, rồi in, lưu PDF hoặc tải ảnh cho bác sĩ xem.'],
  },
  {
    icon: Lock,
    title: 'Riêng tư',
    points: [
      'Lúc đầu app chưa khóa. Bấm nút ổ khóa để tạo mã PIN 6 số, từ đó nút này khóa app ngay.',
      'Quên mã PIN thì không khôi phục được, chỉ có thể xóa toàn bộ nhật ký và làm lại.',
      'Nhật ký gắn với trình duyệt này. Đổi máy, dùng chế độ ẩn danh hoặc xóa dữ liệu trình duyệt sẽ không thấy lại được.',
    ],
  },
];

export default function HelpModal({ open, onClose }) {
  return (
    <Popup
      open={open}
      onClose={onClose}
      title="Hướng dẫn sử dụng"
      subtitle="Đọc nhanh trong một phút"
      footer={
        <button type="button" className="btn btn-primary w-full" onClick={onClose}>
          Mình hiểu rồi
        </button>
      }
    >
      <div className="grid gap-3">
        {SECTIONS.map(({ icon: Icon, title, points }) => (
          <section key={title} className="rounded-2xl bg-[#faf5fb] p-3">
            <h3 className="flex items-center gap-2 font-extrabold">
              <Icon className="size-5 shrink-0 text-[#e0605a]" />
              {title}
            </h3>
            <ul className="mt-1 list-disc space-y-1 pl-5 text-sm">
              {points.map((point) => (
                <li key={point}>{point}</li>
              ))}
            </ul>
          </section>
        ))}
      </div>
    </Popup>
  );
}
