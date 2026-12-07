import { longDate } from '@/shared/lib/date';

const METHODS = {
  cold_start: 'Tạm tính',
  ovulation_signal: 'Theo tín hiệu hoa nở',
  weighted_average: 'Theo lịch sử của bạn',
};

function timing(days) {
  if (days > 0) return `Còn ${days} ngày`;
  if (days === 0) return 'Dự kiến hôm nay';
  return `Đã trễ ${-days} ngày`;
}

export default function PredictionCard({ prediction }) {
  const percent = prediction.confidence_percent;

  return (
    <section className="card p-5" aria-labelledby="prediction-title">
      <div className="flex items-center justify-between gap-2">
        <h2 id="prediction-title" className="font-extrabold">
          Mùa dâu dự kiến
        </h2>
        <span className="rounded-full bg-lavender/50 px-2 py-0.5 text-xs font-bold">{METHODS[prediction.method]}</span>
      </div>

      <div className="mt-2 flex items-center justify-between gap-4">
        <div>
          <p className="text-6xl font-black tracking-tight" data-testid="predicted-date">
            {prediction.predicted_date_label}
          </p>
          <p className="text-sm font-bold text-muted">{longDate(prediction.predicted_date)}</p>
          <p className="mt-2 font-extrabold">
            {timing(prediction.days_until)} · ±{prediction.margin_days} ngày
          </p>
        </div>
        <div
          className="grid size-24 shrink-0 place-items-center rounded-full"
          style={{ background: `conic-gradient(var(--color-coral) ${percent}%, #fbe9ee 0)` }}
          role="img"
          aria-label={`Độ tin cậy ${percent}%`}
        >
          <div className="grid size-[76px] place-items-center rounded-full bg-white text-center leading-none">
            <div>
              <p className="text-2xl font-black" data-testid="confidence">
                {percent}%
              </p>
              <p className="mt-1 text-[10px] font-bold text-muted">tin cậy</p>
            </div>
          </div>
        </div>
      </div>
      <p className="mt-3 text-sm text-muted">{prediction.explanation}</p>
    </section>
  );
}
