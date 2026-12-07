import { fullDate } from '@/shared/lib/date';
import { alertTitle, COLUMNS, statsLine, SUPPLEMENT_TITLE, supplementLines, toCells } from './format';

export default function SummaryDocument({ summary }) {
  const supplements = supplementLines(summary);
  return (
    <div>
      <p className="text-sm text-muted">
        {summary.user.display_name} · Lập ngày {fullDate(summary.generated_on)}
      </p>
      <p className="mt-1 text-sm font-bold">{statsLine(summary)}</p>

      {summary.rows.length ? (
        <table className="mt-3 w-full table-fixed border-collapse text-left text-[11px] sm:text-sm">
          <thead>
            <tr>
              {COLUMNS.map((column) => (
                <th key={column} scope="col" className="border-b-2 border-[#e8d3da] py-2 pr-1 align-bottom">
                  {column}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {summary.rows.map((row) => (
              <tr key={row.start_date}>
                {toCells(row).map((cell, index) => (
                  <td
                    key={COLUMNS[index]}
                    className={`border-b border-[#f1e2e7] py-2 pr-1 align-top break-words ${
                      cell.alert ? 'font-extrabold text-[#c62828]' : ''
                    }`}
                  >
                    {cell.text}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      ) : (
        <p className="mt-3 rounded-2xl bg-[#faf3f6] p-3 text-sm">Chưa ghi nhận kỳ kinh nào.</p>
      )}

      {supplements.length > 0 && (
        <section className="mt-4">
          <h3 className="font-extrabold">{SUPPLEMENT_TITLE}</h3>
          <ul className="mt-1 list-disc pl-5 text-sm">
            {supplements.map((line) => (
              <li key={line}>{line}</li>
            ))}
          </ul>
        </section>
      )}

      {summary.alerts.length > 0 && (
        <section className="mt-4">
          <h3 className="font-extrabold text-[#bf360c]">Cảnh báo đang hiệu lực</h3>
          <ul className="mt-1 list-disc pl-5 text-sm">
            {summary.alerts.map((alert) => (
              <li key={alert.id}>
                <strong>{alertTitle(alert)}:</strong> {alert.message}
              </li>
            ))}
          </ul>
        </section>
      )}
      <p className="mt-4 text-xs text-muted">Dữ liệu do người dùng tự ghi nhận, chỉ dùng để tham khảo khi thăm khám.</p>
    </div>
  );
}
