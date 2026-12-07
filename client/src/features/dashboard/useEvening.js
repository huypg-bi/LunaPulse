'use client';

import { useEffect, useState } from 'react';

const EVENING_HOUR = 19;

/** True from 19:00 on the phone's clock; checked every minute. */
export function useEvening() {
  const [evening, setEvening] = useState(false);

  useEffect(() => {
    const check = () => setEvening(new Date().getHours() >= EVENING_HOUR);
    check();
    const timer = setInterval(check, 60_000);
    return () => clearInterval(timer);
  }, []);

  return evening;
}
