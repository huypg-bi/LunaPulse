'use client';

import { Sparkles, X } from 'lucide-react';
import { useEffect, useState } from 'react';
import { api } from '@/shared/lib/api';
import ReviewContent from './ReviewContent';

const DISMISSED = 'lunapulse.review.dismissed';

// Private browsing may refuse storage; the card then just comes back.
function readDismissed() {
  try {
    return localStorage.getItem(DISMISSED);
  } catch {
    return null;
  }
}

/** Offered for a few days after a period ends; the server decides when. */
export default function ReviewCard({ version }) {
  const [review, setReview] = useState(null);
  const [dismissed, setDismissed] = useState(null);

  useEffect(() => {
    let current = true;
    setDismissed(readDismissed());
    api
      .latestReview()
      .then((data) => current && setReview(data.review))
      .catch(() => current && setReview(null)); // a bonus card: stay quiet
    return () => {
      current = false;
    };
  }, [version]);

  if (!review || review.period_id === dismissed) return null;

  function dismiss() {
    setDismissed(review.period_id);
    try {
      localStorage.setItem(DISMISSED, review.period_id);
    } catch {
      // Closed for this visit only.
    }
  }

  return (
    <section className="card border-2 border-lavender p-4" aria-labelledby="review-title">
      <div className="flex items-start justify-between gap-2">
        <h2 id="review-title" className="pt-2 font-extrabold">
          Tổng kết mùa dâu vừa qua
          <Sparkles className="ml-1 inline size-4 align-[-2px] text-[#7e57c2]" />
        </h2>
        <button
          type="button"
          className="grid size-11 shrink-0 cursor-pointer place-items-center rounded-full bg-[#faf5fb] text-muted"
          aria-label="Đóng tổng kết"
          onClick={dismiss}
        >
          <X className="size-4" />
        </button>
      </div>
      <ReviewContent review={review} />
    </section>
  );
}
