'use client';

import { BellOff, BellRing, Send } from 'lucide-react';
import { useEffect, useState } from 'react';
import { api } from '@/shared/lib/api';
import Popup from '@/shared/ui/Popup';
import { isSubscribed, pushSupported, subscribe, unsubscribe } from './push';

// The server is only awake in the evening, so these are the times it can keep.
const TIMES = ['19:00', '19:15', '19:30', '19:45', '20:00', '20:15', '20:30', '20:45', '21:00'];
const DEFAULT_TIME = '21:00';

function Note({ children }) {
  return <p className="rounded-2xl bg-[#fff6e5] p-3 text-sm">{children}</p>;
}

/** Evening reminder settings. Remount (change `key`) to reload. */
export default function ReminderModal({ open, onClose }) {
  const [status, setStatus] = useState(null);
  const [supported, setSupported] = useState(true);
  const [on, setOn] = useState(false);
  const [time, setTime] = useState(DEFAULT_TIME);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [done, setDone] = useState('');

  useEffect(() => {
    if (!open) return;
    (async () => {
      try {
        const next = await api.reminder();
        const can = pushSupported();
        setSupported(can);
        setStatus(next);
        setTime(TIMES.includes(next.time) ? next.time : DEFAULT_TIME);
        setOn(next.enabled && can && (await isSubscribed()));
      } catch (cause) {
        setError(cause.message);
      }
    })();
  }, [open]);

  async function run(action, message) {
    setBusy(true);
    setError('');
    setDone('');
    try {
      await action();
      setDone(message);
    } catch (cause) {
      setError(cause.message);
    } finally {
      setBusy(false);
    }
  }

  const save = () =>
    run(async () => {
      const subscription = await subscribe(status.public_key);
      await api.saveReminder(time, subscription);
      setOn(true);
    }, `Mèo sẽ nhắc lúc ${time} nếu hôm đó bạn chưa check-in.`);

  const turnOff = () =>
    run(async () => {
      await api.removeReminder();
      await unsubscribe();
      setOn(false);
    }, 'Đã tắt nhắc nhở.');

  const test = () => run(() => api.testReminder(), 'Đã gửi thử, đợi vài giây nhé.');

  const ready = status?.available && supported;

  return (
    <Popup open={open} onClose={onClose} title="Nhắc check-in buổi tối" subtitle="Mèo gọi nhẹ, kể cả khi đã đóng app">
      <div className="grid gap-3 pb-1">
        {status && !status.available && <Note>Máy chủ chưa bật tính năng nhắc nhở (thiếu khóa VAPID).</Note>}
        {status?.available && !supported && (
          <Note>
            Trình duyệt này chưa nhận được thông báo. Trên iPhone, hãy thêm LunaPulse ra màn hình chính rồi mở từ đó.
          </Note>
        )}

        {ready && (
          <>
            <label className="flex items-center justify-between gap-3">
              <span className="font-extrabold">Giờ nhắc</span>
              <select
                value={time}
                onChange={(event) => setTime(event.target.value)}
                className="min-h-12 rounded-full bg-[#faf3f6] px-4 text-base font-bold"
              >
                {TIMES.map((value) => (
                  <option key={value}>{value}</option>
                ))}
              </select>
            </label>
            <button type="button" className="btn btn-primary" disabled={busy} onClick={save}>
              <BellRing className="size-5" />
              {on ? 'Lưu giờ mới' : 'Bật nhắc nhở'}
            </button>
            {on && (
              <div className="grid grid-cols-2 gap-3">
                <button type="button" className="btn btn-soft" disabled={busy} onClick={test}>
                  <Send className="size-4" />
                  Gửi thử
                </button>
                <button type="button" className="btn btn-soft" disabled={busy} onClick={turnOff}>
                  <BellOff className="size-4" />
                  Tắt nhắc
                </button>
              </div>
            )}
          </>
        )}

        {done && (
          <p role="status" className="text-sm font-bold text-[#256029]">
            {done}
          </p>
        )}
        {error && (
          <p role="alert" className="text-sm font-bold text-[#c62828]">
            {error}
          </p>
        )}
        <p className="text-xs text-muted">
          Thông báo chỉ ghi một lời gọi của mèo, không có từ ngữ riêng tư. Chọn được từ 19:00 đến 21:00, giờ Việt Nam.
        </p>
      </div>
    </Popup>
  );
}
