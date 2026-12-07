/** Fired when the server says the app is locked or this browser is unknown. */
export const SESSION_EVENT = 'lunapulse:session';

async function request(method, path, body) {
  let response;
  try {
    response = await fetch(`/api/${path}`, {
      method,
      headers: method === 'GET' ? undefined : { 'Content-Type': 'application/json' },
      body: body ? JSON.stringify(body) : undefined,
      cache: 'no-store',
    });
  } catch {
    throw new Error('Không kết nối được. Kiểm tra mạng rồi thử lại nhé.');
  }
  const data = await response.json().catch(() => null);
  if (!response.ok || !data) {
    if (['locked', 'no_session'].includes(data?.error?.code)) window.dispatchEvent(new Event(SESSION_EVENT));
    const error = new Error(data?.error?.message || 'Có lỗi xảy ra, bạn thử lại nhé.');
    error.code = data?.error?.code;
    error.retryAfter = data?.error?.retry_after_seconds;
    throw error;
  }
  return data;
}

let opening = null;

export const api = {
  // Shared while in flight: two parallel first visits would create two accounts.
  session: () => {
    opening ??= request('POST', 'auth/session').finally(() => {
      opening = null;
    });
    return opening;
  },
  setPin: (pin) => request('POST', 'auth/pin', { pin }),
  unlock: (pin) => request('POST', 'auth/unlock', { pin }),
  lock: () => request('POST', 'auth/lock'),
  resetPin: () => request('POST', 'auth/reset', { confirm: 'delete' }),
  dashboard: () => request('GET', 'dashboard'),
  saveCheckin: (date, entry) => request('PUT', `logs/${date}`, entry),
  startPeriod: (date) => request('POST', 'cycles/start', { date }),
  endPeriod: (date) => request('POST', 'cycles/end', { date }),
  deletePeriod: (id) => request('DELETE', `cycles/${id}`),
  updatePeriod: (id, start, end) => request('PUT', `cycles/${id}`, { start_date: start, end_date: end || null }),
  deleteCheckin: (date) => request('DELETE', `logs/${date}`),
  calendar: (month) => request('GET', `calendar/${month}`),
  latestReview: () => request('GET', 'cycles/latest-review'),
  review: (id) => request('GET', `cycles/${id}/review`),
  reminder: () => request('GET', 'reminder'),
  saveReminder: (time, subscription) => request('PUT', 'reminder', { time, subscription }),
  removeReminder: () => request('DELETE', 'reminder'),
  testReminder: () => request('POST', 'reminder/test'),
  advice: () => request('GET', 'advice'),
  doctorSummary: () => request('GET', 'summary'),
  acknowledgeAlert: (id) => request('POST', `alerts/${id}/ack`),
};
