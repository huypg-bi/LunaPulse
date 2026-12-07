'use client';

import { ArrowDown, ArrowUp } from 'lucide-react';
import Popup from '@/shared/ui/Popup';
import AdviceList from './AdviceList';

function PredictionUpdate({ result }) {
  const { prediction, confidence_delta: delta, date_shift_days: shift } = result;

  if (prediction.method !== 'ovulation_signal') {
    return (
      <p className="rounded-2xl bg-[#fff6e5] p-3 text-sm">
        Đã ghi nhận tín hiệu. Dự đoán chưa đổi vì tín hiệu rơi vào ngày đang đèn đỏ, đầu chu kỳ hoặc sát mùa dâu nên chưa
        đủ để đoán mùa hoa nở.
      </p>
    );
  }

  return (
    <div className="rounded-card bg-gradient-to-br from-blush/60 to-lavender/60 p-4 text-center">
      <p className="text-sm font-bold">Mùa dâu dự kiến mới</p>
      <p className="text-5xl font-black tracking-tight">{prediction.predicted_date_label}</p>
      <p className="mt-1 text-sm font-bold">
        {/* Without a recorded period there is no earlier estimate worth comparing with. */}
        {prediction.has_period_data &&
          `${shift === 0 ? 'Giữ nguyên ngày' : `${shift > 0 ? 'Muộn hơn' : 'Sớm hơn'} ${Math.abs(shift)} ngày`} · `}
        ±{prediction.margin_days} ngày
      </p>
      <p className="mt-3 inline-flex items-center gap-2 rounded-full bg-white px-4 py-2 font-extrabold">
        Độ tin cậy {prediction.confidence_percent}%
        {prediction.has_period_data && delta !== 0 && (
          <span className={`flex items-center ${delta > 0 ? 'text-[#2e7d32]' : 'text-[#c62828]'}`}>
            {delta > 0 ? <ArrowUp className="size-4" /> : <ArrowDown className="size-4" />}
            {delta > 0 ? `+${delta}%` : `${delta}%`}
          </span>
        )}
      </p>
    </div>
  );
}

export default function SmartModal({ open, onClose, result }) {
  if (!result) return null;
  const signal = result.has_ovulation_signal;

  return (
    <Popup
      open={open}
      onClose={onClose}
      title={signal ? 'Đã cập nhật dự đoán' : 'Gợi ý cho hôm nay'}
      footer={
        <button type="button" className="btn btn-primary w-full" onClick={onClose}>
          Mình hiểu rồi
        </button>
      }
    >
      <div className="grid gap-3">
        {signal && <PredictionUpdate result={result} />}
        {result.advice && <AdviceList advice={result.advice} />}
        {signal && <p className="text-xs text-muted">{result.prediction.safety_disclaimer}</p>}
      </div>
    </Popup>
  );
}
