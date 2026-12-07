'use client';

import { Flower2, Plus } from 'lucide-react';
import { useState } from 'react';
import Chip from '@/shared/ui/Chip';
import Popup from '@/shared/ui/Popup';
import { BODY, FLOW, LIFESTYLE, SIGNALS } from './options';

// Selecting one of these clears the other.
const OPPOSITES = { sleep_good: 'insomnia', insomnia: 'sleep_good' };

function toggleIn(list, value) {
  if (list.includes(value)) return list.filter((item) => item !== value);
  return [...list.filter((item) => item !== OPPOSITES[value]), value];
}

function Group({ title, icon: TitleIcon, hint, options, isSelected, onToggle }) {
  return (
    <fieldset className="mt-4">
      <legend className="mb-2 font-extrabold">
        {title}
        {TitleIcon && <TitleIcon className="ml-1 inline size-4 align-[-2px] text-[#d6618f]" />}{' '}
        <span className="whitespace-nowrap text-xs font-semibold text-muted">· {hint}</span>
      </legend>
      <div className="flex flex-wrap gap-2">
        {options.map(({ value, label, icon: Icon }) => (
          <Chip key={value} selected={isSelected(value)} onClick={() => onToggle(value)}>
            {label}
            {Icon && <Icon className="ml-1 inline size-4 align-[-3px]" />}
          </Chip>
        ))}
      </div>
    </fieldset>
  );
}

/** Remount (change `key`) to reload the initial values. */
export default function CheckinSheet({ open, onClose, initial, onSave }) {
  const [lifestyle, setLifestyle] = useState(initial?.lifestyle ?? []);
  const [flow, setFlow] = useState(initial?.flow ?? '');
  const [signals, setSignals] = useState(initial?.ovulation_signals ?? []);
  const [body, setBody] = useState(initial?.body_state ?? '');
  const [note, setNote] = useState(initial?.note ?? '');
  const [showNote, setShowNote] = useState(Boolean(initial?.note));
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const empty = !lifestyle.length && !flow && !signals.length && !body && !note.trim();

  async function save() {
    setSaving(true);
    setError('');
    try {
      await onSave({
        lifestyle,
        flow,
        ovulation_signals: signals,
        body_state: body,
        note: note.trim(),
      });
    } catch (cause) {
      setError(cause.message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <Popup
      open={open}
      onClose={onClose}
      variant="sheet"
      title="Check-in hôm nay"
      subtitle="Chạm để chọn, không cần gõ phím"
      footer={
        <>
          {error && (
            <p role="alert" className="mb-2 text-sm font-bold text-[#c62828]">
              {error}
            </p>
          )}
          <button type="button" className="btn btn-primary w-full" disabled={empty || saving} onClick={save}>
            {saving ? 'Đang lưu…' : 'Lưu check-in'}
          </button>
        </>
      }
    >
      <Group
        title="Giấc ngủ & Sinh hoạt"
        hint="chọn nhiều"
        options={LIFESTYLE}
        isSelected={(value) => lifestyle.includes(value)}
        onToggle={(value) => setLifestyle((list) => toggleIn(list, value))}
      />
      <Group
        title="Tình hình mùa dâu"
        hint="chọn 1"
        options={FLOW}
        isSelected={(value) => flow === value}
        onToggle={(value) => setFlow((current) => (current === value ? '' : value))}
      />
      <Group
        title="Tín hiệu mùa hoa nở"
        icon={Flower2}
        hint="chọn nhiều"
        options={SIGNALS}
        isSelected={(value) => signals.includes(value)}
        onToggle={(value) => setSignals((list) => toggleIn(list, value))}
      />
      <Group
        title="Thể trạng & Mức độ đau"
        hint="chọn 1"
        options={BODY}
        isSelected={(value) => body === value}
        onToggle={(value) => setBody((current) => (current === value ? '' : value))}
      />

      <div className="mt-4">
        {showNote ? (
          <label className="block">
            <span className="mb-1 block text-sm font-bold">Ghi chú riêng</span>
            <textarea
              value={note}
              onChange={(event) => setNote(event.target.value)}
              maxLength={500}
              rows={3}
              className="w-full rounded-2xl bg-[#faf3f6] p-3 text-base"
              placeholder="Chỉ bạn xem được, không gửi cho AI"
            />
          </label>
        ) : (
          <button
            type="button"
            onClick={() => setShowNote(true)}
            className="flex min-h-11 cursor-pointer items-center gap-1 text-sm font-bold text-muted underline decoration-dotted underline-offset-4"
          >
            <Plus className="size-4" />
            Thêm ghi chú riêng (không bắt buộc)
          </button>
        )}
      </div>
    </Popup>
  );
}
