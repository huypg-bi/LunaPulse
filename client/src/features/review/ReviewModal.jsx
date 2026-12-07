'use client';

import { useEffect, useState } from 'react';
import { api } from '@/shared/lib/api';
import Popup from '@/shared/ui/Popup';
import ReviewContent from './ReviewContent';

/** Looks back at the cycle that ended when `periodId` started. */
export default function ReviewModal({ open, onClose, periodId }) {
  const [state, setState] = useState({ id: null, review: null, error: '' });

  useEffect(() => {
    if (!open || !periodId) return undefined;
    let current = true;
    setState({ id: periodId, review: null, error: '' });
    api
      .review(periodId)
      .then((data) => current && setState({ id: periodId, review: data.review, error: '' }))
      .catch((cause) => current && setState({ id: periodId, review: null, error: cause.message }));
    return () => {
      current = false;
    };
  }, [open, periodId]);

  return (
    <Popup open={open} onClose={onClose} title="Tổng kết chu kỳ">
      {state.review ? (
        <ReviewContent review={state.review} />
      ) : (
        <p className="text-sm font-bold text-muted">{state.error || 'Mèo đang xem lại…'}</p>
      )}
    </Popup>
  );
}
