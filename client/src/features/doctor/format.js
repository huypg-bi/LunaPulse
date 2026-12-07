import { fullDate } from '@/shared/lib/date';

export const COLUMNS = ['Ngày bắt đầu', 'Hành kinh', 'Chu kỳ', 'Ra máu', 'Đau'];

// A doctor reads this, so it uses medical wording, not the playful check-in labels.
const FLOW_TERMS = { none: 'Không có', light: 'Ít', medium: 'Vừa', heavy: 'Nhiều', very_heavy: 'Rất nhiều' };
const BODY_TERMS = {
  great: 'Không đau',
  mild_pain: 'Đau nhẹ',
  moderate_pain: 'Đau vừa',
  severe_pain: 'Đau dữ dội',
  fatigue: 'Mệt mỏi',
};

const SUPPLEMENT_TERMS = {
  iron_vitamin: 'Sắt/vitamin',
  cycle_regulator: 'Thuốc điều hòa kinh nguyệt',
  pain_relief: 'Thuốc giảm đau',
};

export const SUPPLEMENT_TITLE = 'Thuốc và thực phẩm bổ sung (người dùng tự ghi nhận)';

/** How often something was taken, one line per cycle that has any. */
export function supplementLines(summary) {
  return summary.rows
    .filter((row) => row.supplement_days > 0)
    .map((row) => {
      const kinds = Object.entries(SUPPLEMENT_TERMS)
        .filter(([code]) => row.supplements[code])
        .map(([code, term]) => `${term} ${row.supplements[code]} ngày`);
      const current = row.cycle_days === null ? ' (hiện tại)' : '';
      return `Chu kỳ từ ${fullDate(row.start_date)}${current}: có dùng ${row.supplement_days}/${row.length_days} ngày — ${
        kinds.join(', ') || 'không ghi rõ loại'
      }.`;
    });
}

const withCount =(label, count) => (count > 1 ? `${label} (${count} ngày)` : label);

/** One table row as text cells; `alert` marks values outside normal limits. */
export function toCells(row) {
  return [
    { text: fullDate(row.start_date) },
    {
      text: row.period_days ? `${row.period_days} ngày` : '—',
      alert: row.period_days > 7,
    },
    {
      text: row.cycle_days ? `${row.cycle_days} ngày` : 'Hiện tại',
      alert: row.cycle_days !== null && (row.cycle_days < 21 || row.cycle_days > 45),
    },
    {
      text: row.max_flow ? withCount(FLOW_TERMS[row.max_flow] ?? '—', row.very_heavy_days) : '—',
      alert: row.very_heavy_days > 0,
    },
    {
      text: row.worst_pain ? withCount(BODY_TERMS[row.worst_pain] ?? '—', row.severe_pain_days) : '—',
      alert: row.severe_pain_days > 0,
    },
  ];
}

/** Tells the doctor apart a red flag from something merely being watched. */
export const alertTitle = (alert) => (alert.is_red_flag ? alert.title : `(Lưu ý) ${alert.title}`);

export function statsLine(summary) {
  if (summary.average_cycle_days === null) return 'Chưa đủ dữ liệu để tính độ dài chu kỳ.';
  const average = summary.average_cycle_days.toLocaleString('vi-VN');
  return `Chu kỳ trung bình ${average} ngày (ngắn nhất ${summary.min_cycle_days}, dài nhất ${summary.max_cycle_days}).`;
}
