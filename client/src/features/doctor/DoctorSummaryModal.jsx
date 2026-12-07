'use client';

import { ImageDown, Printer } from 'lucide-react';
import { useEffect, useState } from 'react';
import { createPortal } from 'react-dom';
import Popup from '@/shared/ui/Popup';
import { api } from '@/shared/lib/api';
import { downloadSummaryImage } from './exportImage';
import SummaryDocument from './SummaryDocument';

export default function DoctorSummaryModal({ open, onClose }) {
  const [summary, setSummary] = useState(null);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!open) return undefined;
    let active = true;
    setSummary(null);
    setError('');
    api
      .doctorSummary()
      .then((data) => active && setSummary(data))
      .catch((cause) => active && setError(cause.message));
    return () => {
      active = false;
    };
  }, [open]);

  return (
    <>
      <Popup
        open={open}
        onClose={onClose}
        wide
        title="Hồ sơ tóm tắt đi khám"
        subtitle="Đưa bác sĩ sản phụ khoa xem trực tiếp"
        footer={
          <div className="grid grid-cols-2 gap-3">
            <button type="button" className="btn btn-soft" disabled={!summary} onClick={() => window.print()}>
              <Printer className="size-5" />
              In / PDF
            </button>
            <button
              type="button"
              className="btn btn-primary"
              disabled={!summary}
              onClick={() => downloadSummaryImage(summary).catch((cause) => setError(cause.message))}
            >
              <ImageDown className="size-5" />
              Tải ảnh
            </button>
          </div>
        }
      >
        {error && (
          <p role="alert" className="mb-2 text-sm font-bold text-[#c62828]">
            {error}
          </p>
        )}
        {!summary && !error && <div className="skeleton h-40 rounded-2xl" />}
        {summary && <SummaryDocument summary={summary} />}
      </Popup>

      {open &&
        summary &&
        createPortal(
          <div className="print-root">
            <h1 className="text-2xl font-black">LunaPulse — Bảng tóm tắt đi khám</h1>
            <SummaryDocument summary={summary} />
          </div>,
          document.body,
        )}
    </>
  );
}
