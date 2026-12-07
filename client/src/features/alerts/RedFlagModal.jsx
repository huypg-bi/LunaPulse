'use client';

import { TriangleAlert } from 'lucide-react';
import Popup from '@/shared/ui/Popup';

export default function RedFlagModal({ open, alerts, onClose, onAcknowledge, onOpenSummary }) {
  return (
    <Popup
      open={open}
      onClose={onClose}
      tone="alert"
      dismissOnBackdrop={false}
      title={
        <span className="flex items-center gap-2">
          <TriangleAlert className="size-5 shrink-0 text-[#d84315]" />
          Cảnh báo y khoa
        </span>
      }
      subtitle="Dữ liệu của bạn chạm ngưỡng nên đi khám"
      footer={
        <div className="grid gap-2">
          <button
            type="button"
            className="btn bg-[#d84315] text-white"
            onClick={onOpenSummary}
          >
            Mở Bảng tóm tắt đi khám
          </button>
          <button type="button" className="btn btn-ghost" onClick={onAcknowledge}>
            Đã hiểu, nhắc lại ở đầu trang
          </button>
        </div>
      }
    >
      <ul role="alert" className="grid gap-2">
        {alerts.map((alert) => (
          <li key={alert.id} className="rounded-2xl bg-[#fff0ea] p-3">
            <p className="font-extrabold text-[#bf360c]">{alert.title}</p>
            <p className="text-sm">{alert.message}</p>
          </li>
        ))}
      </ul>
      <p className="mt-3 text-xs text-muted">
        Đây không phải chẩn đoán. Hãy trao đổi với bác sĩ sản phụ khoa; trường hợp khẩn cấp gọi 115.
      </p>
    </Popup>
  );
}
