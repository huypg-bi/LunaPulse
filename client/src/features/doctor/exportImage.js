import { fullDate } from '@/shared/lib/date';
import { alertTitle, COLUMNS, statsLine, SUPPLEMENT_TITLE, supplementLines, toCells } from './format';

const WIDTH = 900;
const PAD = 40;
const COLUMN_WIDTHS = [160, 120, 130, 205, 205];
const FONT = '"Segoe UI", system-ui, sans-serif';

function wrap(ctx, text, maxWidth) {
  const lines = [];
  let line = '';
  for (const word of text.split(' ')) {
    const next = line ? `${line} ${word}` : word;
    if (ctx.measureText(next).width > maxWidth && line) {
      lines.push(line);
      line = word;
    } else {
      line = next;
    }
  }
  if (line) lines.push(line);
  return lines;
}

// Draws the summary and returns the height used.
function draw(ctx, summary) {
  let y = PAD;
  const paragraph = (text, size, { bold = false, color = '#222', gap = 6 } = {}) => {
    ctx.font = `${bold ? '700' : '400'} ${size}px ${FONT}`;
    ctx.fillStyle = color;
    for (const line of wrap(ctx, text, WIDTH - PAD * 2)) {
      y += size * 1.35;
      ctx.fillText(line, PAD, y);
    }
    y += gap;
  };
  const rule = () => {
    ctx.fillStyle = '#ddd';
    ctx.fillRect(PAD, y, WIDTH - PAD * 2, 1);
  };

  paragraph('LunaPulse — Bảng tóm tắt đi khám', 28, { bold: true });
  paragraph(`Người dùng: ${summary.user.display_name} · Lập ngày ${fullDate(summary.generated_on)}`, 16, {
    color: '#555',
  });
  paragraph(statsLine(summary), 17, { gap: 18 });

  const row = (cells, header) => {
    ctx.font = `${header ? '700' : '400'} 15px ${FONT}`;
    const wrapped = cells.map((cell, i) => wrap(ctx, cell.text, COLUMN_WIDTHS[i] - 12));
    const height = Math.max(...wrapped.map((lines) => lines.length)) * 21 + 14;
    let x = PAD;
    wrapped.forEach((lines, i) => {
      ctx.font = `${header || cells[i].alert ? '700' : '400'} 15px ${FONT}`;
      ctx.fillStyle = cells[i].alert ? '#c62828' : '#222';
      lines.forEach((line, n) => ctx.fillText(line, x + 4, y + 22 + n * 21));
      x += COLUMN_WIDTHS[i];
    });
    y += height;
    rule();
  };

  row(COLUMNS.map((text) => ({ text })), true);
  if (summary.rows.length) summary.rows.forEach((item) => row(toCells(item)));
  else paragraph('Chưa ghi nhận kỳ kinh nào.', 15);
  y += 18;

  const supplements = supplementLines(summary);
  if (supplements.length) {
    paragraph(SUPPLEMENT_TITLE, 18, { bold: true });
    supplements.forEach((line) => paragraph(`• ${line}`, 15));
    y += 12;
  }

  if (summary.alerts.length) {
    paragraph('Cảnh báo đang hiệu lực', 18, { bold: true, color: '#bf360c' });
    summary.alerts.forEach((alert) => paragraph(`• ${alertTitle(alert)}: ${alert.message}`, 15));
  }
  paragraph('Dữ liệu do người dùng tự ghi nhận, chỉ dùng để tham khảo khi thăm khám.', 13, { color: '#666' });
  return y + PAD;
}

/** Renders the summary to a PNG and downloads it. */
export async function downloadSummaryImage(summary) {
  const measure = document.createElement('canvas').getContext('2d');
  const height = Math.ceil(draw(measure, summary));

  const canvas = document.createElement('canvas');
  const scale = 2;
  canvas.width = WIDTH * scale;
  canvas.height = height * scale;
  const ctx = canvas.getContext('2d');
  ctx.scale(scale, scale);
  ctx.fillStyle = '#fff';
  ctx.fillRect(0, 0, WIDTH, height);
  draw(ctx, summary);

  const blob = await new Promise((resolve) => canvas.toBlob(resolve, 'image/png'));
  if (!blob) throw new Error('Trình duyệt không tạo được ảnh.');
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = `lunapulse-tom-tat-${summary.generated_on}.png`;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
