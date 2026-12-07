'use client';

import {
  Bell,
  CalendarDays,
  Check,
  Cherry,
  ChevronRight,
  CircleQuestionMark,
  CloudOff,
  Lock,
  LockOpen,
  PawPrint,
  Plus,
  Sprout,
  Stethoscope,
  TriangleAlert,
} from 'lucide-react';
import { useEffect, useState } from 'react';
import NoticeCard from '@/features/alerts/NoticeCard';
import RedFlagModal from '@/features/alerts/RedFlagModal';
import { useLock } from '@/features/auth/AuthGate';
import CalendarModal from '@/features/calendar/CalendarModal';
import CheckinSheet from '@/features/checkin/CheckinSheet';
import DoctorSummaryModal from '@/features/doctor/DoctorSummaryModal';
import HelpModal from '@/features/help/HelpModal';
import AdviceCard from '@/features/insights/AdviceCard';
import SmartModal from '@/features/insights/SmartModal';
import MascotStage from '@/features/mascot/MascotStage';
import { MOODS, moodFrom, timelyQuote } from '@/features/mascot/moods';
import EditPeriodModal from '@/features/period/EditPeriodModal';
import PeriodHistory from '@/features/period/PeriodHistory';
import PeriodModal from '@/features/period/PeriodModal';
import ReminderModal from '@/features/reminder/ReminderModal';
import ReviewCard from '@/features/review/ReviewCard';
import ReviewModal from '@/features/review/ReviewModal';
import { api } from '@/shared/lib/api';
import { longDate, shortDate } from '@/shared/lib/date';
import FertilityCard from './FertilityCard';
import PredictionCard from './PredictionCard';
import { useDashboard } from './useDashboard';
import { useEvening } from './useEvening';

// Padding with a matching negative margin keeps card shadows from being clipped.
const SCROLL = 'lg:-m-3 lg:min-h-0 lg:overflow-y-auto lg:p-3';
const SCROLL_WIDE = 'xl:-m-3 xl:min-h-0 xl:overflow-y-auto xl:p-3';
// Four header buttons must fit next to the logo on a 360px phone.
const ICON_BUTTON = 'btn btn-soft size-11 min-h-11 px-0 min-[420px]:size-12';

export default function DashboardScreen() {
  const { data, error, version, refresh } = useDashboard();
  const { hasPin, lock } = useLock();
  const evening = useEvening();
  const [checkin, setCheckin] = useState({ open: false, key: 0, date: null, initial: null, period: null });
  const [calendarOpen, setCalendarOpen] = useState(false);
  const [editing, setEditing] = useState({ open: false, key: 0, period: null });
  const [reviewing, setReviewing] = useState({ open: false, periodId: null });
  const [reminder, setReminder] = useState({ open: false, key: 0 });
  const [period, setPeriod] = useState({ open: false, key: 0, mode: 'start' });
  const [smart, setSmart] = useState({ open: false, result: null });
  const [doctorOpen, setDoctorOpen] = useState(false);
  const [alertsReopened, setAlertsReopened] = useState(false);
  const [helpOpen, setHelpOpen] = useState(false);
  const [dismissed, setDismissed] = useState([]);
  const [toast, setToast] = useState('');

  useEffect(() => {
    if (!toast) return undefined;
    const timer = setTimeout(() => setToast(''), 3000);
    return () => clearTimeout(timer);
  }, [toast]);

  if (!data) {
    return (
      <main className="mx-auto grid min-h-dvh max-w-md place-content-center gap-4 p-6 text-center">
        {error ? (
          <>
            <CloudOff className="mx-auto size-10 text-muted" />
            <p role="alert" className="font-bold">
              {error}
            </p>
            <button type="button" className="btn btn-primary" onClick={refresh}>
              Thử lại
            </button>
          </>
        ) : (
          <p className="font-bold text-muted">Đang tải LunaPulse…</p>
        )}
      </main>
    );
  }

  const { prediction, alerts, today_log: todayLog, ongoing_period: ongoing } = data;
  const moodName = moodFrom(todayLog);
  const started = prediction.has_period_data;
  const lockLabel = hasPin ? 'Khóa' : 'Tạo mã PIN';
  const LockIcon = hasPin ? Lock : LockOpen;

  const redFlags = alerts.filter((alert) => alert.is_red_flag);
  const notices = alerts.filter((alert) => !alert.is_red_flag && !alert.acknowledged);

  // New red flags pop up by themselves, but never on top of a form being filled.
  const unseen = redFlags.filter((alert) => !alert.acknowledged && !dismissed.includes(alert.id));
  const busy =
    checkin.open || period.open || doctorOpen || helpOpen || calendarOpen || editing.open || reviewing.open || reminder.open;
  const redFlagOpen = redFlags.length > 0 && !busy && (alertsReopened || unseen.length > 0);

  const closeAlerts = () => {
    setDismissed(redFlags.map((alert) => alert.id));
    setAlertsReopened(false);
  };

  async function acknowledge(list) {
    try {
      await Promise.all(list.map((alert) => api.acknowledgeAlert(alert.id)));
      await refresh();
    } catch (cause) {
      setToast(cause.message);
    }
  }

  function acknowledgeRedFlags() {
    closeAlerts();
    acknowledge(redFlags);
  }

  function openSummary() {
    closeAlerts();
    setDoctorOpen(true);
  }

  const closeCheckin = () => setCheckin((state) => ({ ...state, open: false }));
  const closeEditing = () => setEditing((state) => ({ ...state, open: false }));

  async function saveCheckin(entry) {
    const { date } = checkin;
    const result = await api.saveCheckin(date, entry);
    closeCheckin();
    // Advice and the new estimate are news only for today.
    const isToday = date === data.today;
    if (isToday && (result.has_ovulation_signal || result.has_symptoms)) setSmart({ open: true, result });
    else setToast(isToday ? 'Đã lưu check-in hôm nay' : `Đã lưu ngày ${shortDate(date)}`);
    await refresh();
  }

  async function deleteCheckin() {
    await api.deleteCheckin(checkin.date);
    closeCheckin();
    setToast('Đã xóa ghi nhận');
    await refresh();
  }

  async function confirmPeriod(date) {
    if (period.mode === 'end') await api.endPeriod(date);
    else await api.startPeriod(date);
    setPeriod((state) => ({ ...state, open: false }));
    setToast(period.mode === 'end' ? 'Đã ghi ngày hết dâu' : 'Đã ghi mùa dâu mới');
    await refresh();
  }

  async function updatePeriod(id, start, end) {
    await api.updatePeriod(id, start, end);
    closeEditing();
    setToast('Đã sửa mùa dâu');
    await refresh();
  }

  async function deletePeriod(id) {
    await api.deletePeriod(id);
    closeEditing();
    setToast('Đã xóa mùa dâu');
    await refresh();
  }

  const pickDay = (date, initial, onPeriod) =>
    setCheckin((state) => ({ open: true, key: state.key + 1, date, initial, period: onPeriod }));
  const openCheckin = () => pickDay(data.today, todayLog, null);
  const editPeriod = (target) => setEditing((state) => ({ open: true, key: state.key + 1, period: target }));
  const openPeriod = () =>
    setPeriod((state) => ({ open: true, key: state.key + 1, mode: ongoing ? 'end' : 'start' }));

  return (
    <>
      <div
        className={`mx-auto px-4 pb-44 lg:flex lg:h-dvh lg:flex-col lg:px-8 lg:pb-4 ${started ? 'max-w-7xl' : 'max-w-5xl'}`}
      >
        <header className="flex items-center justify-between gap-2 py-4">
          <div className="min-w-0">
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img src="/logo/logo-header.png" alt="LunaPulse" width={524} height={130} className="h-8 w-auto object-contain object-left min-[420px]:h-9" />
            <p className="whitespace-nowrap text-xs font-semibold text-muted min-[420px]:text-sm">{longDate(data.today)}</p>
          </div>
          <div className="flex shrink-0 gap-1 min-[420px]:gap-2">
            {/* Narrow phones only have room for the icon. */}
            <button
              type="button"
              className={`${ICON_BUTTON} whitespace-nowrap text-sm min-[480px]:w-auto min-[480px]:px-5`}
              aria-label="Đi khám"
              title="Đi khám"
              onClick={() => setDoctorOpen(true)}
            >
              <Stethoscope className="size-5" />
              <span className="hidden min-[480px]:inline">Đi khám</span>
            </button>
            <button
              type="button"
              className={ICON_BUTTON}
              aria-label="Nhắc check-in"
              title="Nhắc check-in"
              onClick={() => setReminder((state) => ({ open: true, key: state.key + 1 }))}
            >
              <Bell className="size-5" />
            </button>
            <button
              type="button"
              className={ICON_BUTTON}
              aria-label="Hướng dẫn sử dụng"
              title="Hướng dẫn sử dụng"
              onClick={() => setHelpOpen(true)}
            >
              <CircleQuestionMark className="size-5" />
            </button>
            <button type="button" className={ICON_BUTTON} aria-label={lockLabel} title={lockLabel} onClick={lock}>
              <LockIcon className="size-5" />
            </button>
          </div>
        </header>

        {error && (
          <p role="alert" className="mb-3 rounded-2xl bg-[#fff0ea] p-3 text-sm font-bold">
            {error}
          </p>
        )}
        {redFlags.length > 0 && (
          <button
            type="button"
            onClick={() => setAlertsReopened(true)}
            className="mb-4 flex min-h-12 w-full cursor-pointer items-center justify-between gap-2 rounded-2xl border-2 border-[#f4511e] bg-[#fff0ea] px-4 py-2 text-left font-extrabold text-[#bf360c]"
          >
            <span className="flex items-center gap-2">
              <TriangleAlert className="size-5 shrink-0" />
              {redFlags.length} cảnh báo y khoa
            </span>
            <span className="flex items-center text-sm">
              Xem <ChevronRight className="size-4" />
            </span>
          </button>
        )}
        {notices.length > 0 && (
          <div className="mb-4 grid gap-3">
            {notices.map((notice) => (
              <NoticeCard key={notice.id} notice={notice} onAcknowledge={(item) => acknowledge([item])} />
            ))}
          </div>
        )}

        {/* Desktop fits one screen; a column only scrolls (without a bar) if its content is taller. */}
        <main
          className={`grid gap-4 lg:min-h-0 lg:flex-1 lg:grid-rows-[minmax(0,1fr)] lg:gap-6 ${
            started ? 'lg:grid-cols-[minmax(0,5fr)_minmax(0,6fr)] xl:grid-cols-3' : 'lg:grid-cols-2'
          }`}
        >
          <div className="grid min-w-0 gap-4 lg:flex lg:min-h-0 lg:flex-col">
            <section
              className={`card overflow-hidden lg:flex lg:min-h-0 lg:flex-1 lg:flex-col ${
                started ? 'lg:max-h-[400px]' : 'lg:max-h-[444px]'
              }`}
              style={{ background: MOODS[moodName].background }}
            >
              <MascotStage mood={moodName} timely={timelyQuote(prediction, ongoing && !data.period_needs_end_date)} />
              {evening && !todayLog && (
                <button
                  type="button"
                  onClick={openCheckin}
                  className="flex min-h-11 w-full shrink-0 cursor-pointer items-center justify-center gap-2 bg-[#fff3c4] px-3 py-2 text-sm font-extrabold text-[#7a5200]"
                >
                  <PawPrint className="size-4 shrink-0" />
                  Hôm nay thế nào? Check-in 5 giây nhé
                </button>
              )}
              <div className="flex flex-wrap items-center justify-between gap-x-2 gap-y-1 bg-white/70 px-4 py-3 text-sm font-extrabold sm:px-5">
                <span className="whitespace-nowrap">
                  {data.cycle_day ? `Ngày ${data.cycle_day} của chu kỳ` : 'Chưa có dữ liệu mùa dâu'}
                </span>
                <span className="flex items-center gap-1 whitespace-nowrap text-muted">
                  {ongoing && !data.period_needs_end_date ? (
                    'Đang mùa dâu'
                  ) : todayLog ? (
                    <>
                      Đã check-in <Check className="size-4" />
                    </>
                  ) : (
                    'Chưa check-in'
                  )}
                </span>
              </div>
            </section>

            {/* Thumb zone on phones, inline under the mascot on desktop. */}
            <nav
              aria-label="Thao tác nhanh"
              className="fixed inset-x-0 bottom-0 z-20 grid shrink-0 gap-3 rounded-t-card bg-white/95 px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] shadow-[0_-8px_30px_-12px_rgb(196_128_140/0.45)] backdrop-blur lg:static lg:rounded-card lg:p-4 lg:shadow-clay"
            >
              <button type="button" className="btn btn-primary text-lg" onClick={openCheckin}>
                <Plus className="size-5" />
                Ghi nhận hôm nay
              </button>
              <div className="flex gap-3">
                <button type="button" className="btn btn-soft flex-1" onClick={openPeriod}>
                  {ongoing ? (
                    'Hết mùa dâu'
                  ) : (
                    <>
                      Dâu tới rồi
                      <Cherry className="size-5 text-[#c2334d]" />
                    </>
                  )}
                </button>
                <button type="button" className="btn btn-soft" onClick={() => setCalendarOpen(true)}>
                  <CalendarDays className="size-5" />
                  Lịch
                </button>
              </div>
            </nav>
          </div>

          {/* One scrolling column on small laptops, two columns on wide screens. */}
          <div className={`grid min-w-0 content-start gap-4 ${started ? `${SCROLL} xl:contents` : ''}`}>
            <div className={`grid min-w-0 content-start gap-4 ${started ? SCROLL_WIDE : ''}`}>
              {!started && (
                <section className="card border-2 border-dashed border-blush p-5">
                  <h2 className="flex items-center gap-2 font-extrabold">
                    <Sprout className="size-5 shrink-0 text-[#2e7d32]" />
                    Mới bắt đầu cũng không sao
                  </h2>
                  <p className="mt-1 text-balance text-sm text-muted">
                    Bấm “Dâu tới rồi” và chọn ngày đầu của mùa dâu gần nhất bạn nhớ. Dự đoán và gợi ý sẽ hiện ra từ đó.
                  </p>
                </section>
              )}
              {data.period_needs_end_date && (
                <section className="card border-2 border-blush p-5">
                  <h2 className="font-extrabold">Mùa dâu đã hết chưa?</h2>
                  <p className="mt-1 text-sm text-muted">
                    Mùa dâu bắt đầu ngày {shortDate(ongoing.start_date)} chưa có ngày kết thúc. Ghi lại để đếm số ngày cho
                    đúng. Nếu đèn đỏ vẫn còn, hãy check-in tình hình hôm nay nhé.
                  </p>
                  <button type="button" className="btn btn-soft mt-3 w-full" onClick={openPeriod}>
                    Ghi ngày hết dâu
                  </button>
                </section>
              )}
              {started && <ReviewCard version={version} />}
              {/* Without a period or an ovulation sign the date would only be a placeholder. */}
              {(started || prediction.method === 'ovulation_signal') && <PredictionCard prediction={prediction} />}
              {started && <FertilityCard prediction={prediction} />}
            </div>
            {started && (
              <div className={`grid min-w-0 content-start gap-4 ${SCROLL_WIDE}`}>
                <AdviceCard version={version} />
                <PeriodHistory
                  periods={data.recent_periods}
                  total={data.period_count}
                  onEdit={editPeriod}
                  onReview={(target) => setReviewing({ open: true, periodId: target.id })}
                />
              </div>
            )}
          </div>
        </main>
      </div>

      {toast && (
        <p
          role="status"
          className="toast fixed inset-x-4 top-4 z-30 mx-auto w-fit max-w-[90%] rounded-full bg-ink px-5 py-3 text-sm font-bold text-white shadow-lg"
        >
          {toast}
        </p>
      )}

      {/* Before the sheet and editor so that they open above the calendar. */}
      <CalendarModal
        open={calendarOpen}
        onClose={() => setCalendarOpen(false)}
        today={data.today}
        ongoing={ongoing}
        version={version}
        onPickDay={pickDay}
      />
      <CheckinSheet
        key={`checkin-${checkin.key}`}
        open={checkin.open}
        onClose={closeCheckin}
        date={checkin.date}
        today={data.today}
        initial={checkin.initial}
        onSave={saveCheckin}
        onDelete={deleteCheckin}
        onEditPeriod={
          checkin.period
            ? () => {
                closeCheckin();
                editPeriod(checkin.period);
              }
            : undefined
        }
      />
      <EditPeriodModal
        key={`edit-${editing.key}`}
        open={editing.open}
        onClose={closeEditing}
        period={editing.period}
        today={data.today}
        onSave={updatePeriod}
        onDelete={deletePeriod}
      />
      <ReviewModal
        open={reviewing.open}
        periodId={reviewing.periodId}
        onClose={() => setReviewing((state) => ({ ...state, open: false }))}
      />
      <ReminderModal
        key={`reminder-${reminder.key}`}
        open={reminder.open}
        onClose={() => setReminder((state) => ({ ...state, open: false }))}
      />
      <PeriodModal
        key={`period-${period.key}`}
        open={period.open}
        onClose={() => setPeriod((state) => ({ ...state, open: false }))}
        mode={period.mode}
        today={data.today}
        minDate={period.mode === 'end' ? ongoing?.start_date : undefined}
        onConfirm={confirmPeriod}
      />
      <SmartModal
        open={smart.open}
        result={smart.result}
        onClose={() => setSmart((state) => ({ ...state, open: false }))}
      />
      {/* Rendered last so it opens above the smart modal. */}
      <RedFlagModal
        open={redFlagOpen}
        alerts={redFlags}
        onClose={closeAlerts}
        onAcknowledge={acknowledgeRedFlags}
        onOpenSummary={openSummary}
      />
      <DoctorSummaryModal open={doctorOpen} onClose={() => setDoctorOpen(false)} />
      <HelpModal open={helpOpen} onClose={() => setHelpOpen(false)} />
    </>
  );
}
