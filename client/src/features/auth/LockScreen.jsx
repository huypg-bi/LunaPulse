'use client';

import { useCallback, useEffect, useState } from 'react';
import { api } from '@/shared/lib/api';
import Popup from '@/shared/ui/Popup';
import PinLayout from './PinLayout';
import PinPad, { PIN_LENGTH } from './PinPad';

function waitText(seconds) {
  const minutes = Math.floor(seconds / 60);
  return `${minutes}:${String(seconds % 60).padStart(2, '0')}`;
}

export default function LockScreen({ onUnlock, onReset, notice }) {
  const [pin, setPin] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [wait, setWait] = useState(0);
  const [shake, setShake] = useState(0);
  const [forgot, setForgot] = useState(false);
  const [resetError, setResetError] = useState('');

  useEffect(() => {
    if (wait <= 0) return undefined;
    const timer = setTimeout(() => {
      setWait(wait - 1);
      if (wait === 1) setError('');
    }, 1000);
    return () => clearTimeout(timer);
  }, [wait]);

  // The sixth digit unlocks by itself.
  const change = useCallback(
    async (next) => {
      setPin(next);
      setError('');
      if (next.length < PIN_LENGTH) return;
      setBusy(true);
      try {
        await api.unlock(next);
        onUnlock();
      } catch (cause) {
        setError(cause.message);
        setWait(cause.retryAfter ?? 0);
        setShake((count) => count + 1);
        setPin('');
        setBusy(false);
      }
    },
    [onUnlock],
  );

  async function reset() {
    setResetError('');
    try {
      await api.resetPin();
      onReset();
    } catch (cause) {
      setResetError(cause.message);
    }
  }

  return (
    <PinLayout
      title="Nhập mã PIN để mở khóa"
      footer={
        <button
          type="button"
          className="min-h-11 cursor-pointer text-sm font-bold text-muted underline decoration-dotted underline-offset-4"
          onClick={() => setForgot(true)}
        >
          Quên mã PIN?
        </button>
      }
    >
      <PinPad
        pin={pin}
        onChange={change}
        disabled={busy || wait > 0}
        shake={shake}
        message={wait > 0 ? `${error} Thử lại sau ${waitText(wait)}.` : error || notice}
      />

      <Popup open={forgot} onClose={() => setForgot(false)} title="Xóa nhật ký để tạo mã mới?">
        <p className="text-sm">
          Mã PIN không khôi phục được. Muốn vào lại, <strong>toàn bộ nhật ký trên trình duyệt này sẽ bị xóa vĩnh viễn</strong>
          : mùa dâu, check-in và cảnh báo.
        </p>
        {resetError && (
          <p role="alert" className="mt-2 text-sm font-bold text-[#c62828]">
            {resetError}
          </p>
        )}
        <div className="mt-4 grid gap-2">
          <button type="button" className="btn btn-primary" onClick={() => setForgot(false)}>
            Giữ lại, thử nhớ mã
          </button>
          <button type="button" className="btn bg-[#d84315] text-white" onClick={reset}>
            Xóa hết và tạo mã mới
          </button>
        </div>
      </Popup>
    </PinLayout>
  );
}
