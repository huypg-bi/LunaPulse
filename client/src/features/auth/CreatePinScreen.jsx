'use client';

import { useCallback, useState } from 'react';
import { api } from '@/shared/lib/api';
import PinLayout from './PinLayout';
import PinPad from './PinPad';

/** Choose a PIN, tick, type it again, tick. */
export default function CreatePinScreen({ onDone, onCancel }) {
  const [first, setFirst] = useState('');
  const [pin, setPin] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [shake, setShake] = useState(0);
  const repeating = first !== '';

  const change = useCallback((next) => {
    setPin(next);
    setError('');
  }, []);

  const confirm = useCallback(async () => {
    if (!repeating) {
      setFirst(pin);
      setPin('');
      return;
    }
    if (pin !== first) {
      setFirst('');
      setPin('');
      setError('Hai mã không giống nhau. Bạn tạo lại nhé.');
      setShake((count) => count + 1);
      return;
    }
    setBusy(true);
    try {
      await api.setPin(pin);
      onDone();
    } catch (cause) {
      setError(cause.message);
      setShake((count) => count + 1);
      setBusy(false);
    }
  }, [repeating, pin, first, onDone]);

  return (
    <PinLayout
      title={repeating ? 'Nhập lại mã PIN' : 'Tạo mã PIN 6 số'}
      hint={repeating ? 'Nhập đúng mã vừa tạo rồi bấm dấu tick' : 'Chọn mã rồi bấm dấu tick'}
      footer={
        <button
          type="button"
          className="min-h-11 cursor-pointer text-sm font-bold text-muted underline decoration-dotted underline-offset-4"
          onClick={onCancel}
        >
          Để sau
        </button>
      }
    >
      <PinPad pin={pin} onChange={change} onConfirm={confirm} disabled={busy} shake={shake} message={error} />
    </PinLayout>
  );
}
