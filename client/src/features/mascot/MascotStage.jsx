'use client';

import dynamic from 'next/dynamic';
import { Component, useEffect, useMemo, useRef, useState } from 'react';
import { MOODS } from './moods';
import { useCutout } from './useCutout';

const MascotScene = dynamic(() => import('./MascotScene'), { ssr: false });

class SceneBoundary extends Component {
  state = { failed: false };

  static getDerivedStateFromError() {
    return { failed: true };
  }

  render() {
    return this.state.failed ? this.props.fallback : this.props.children;
  }
}

function hasWebGL() {
  try {
    const canvas = document.createElement('canvas');
    return Boolean(canvas.getContext('webgl2') || canvas.getContext('webgl'));
  } catch {
    return false;
  }
}

/** Plain image version for devices without WebGL. */
function FlatCat({ cutout, label, tapCount }) {
  const url = useMemo(() => cutout.canvas.toDataURL(), [cutout]);
  return (
    <div className="mascot-breathe size-full">
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img key={tapCount} src={url} alt={label} className={`size-full object-contain ${tapCount ? 'mascot-tap' : ''}`} />
    </div>
  );
}

export default function MascotStage({ mood: moodName, timely }) {
  const mood = MOODS[moodName] ?? MOODS.default;
  // In pain, comfort comes first; otherwise the cycle reminder opens the conversation.
  const extra = timely ? [timely] : [];
  const quotes = moodName === 'pain' ? [...mood.quotes, ...extra] : [...extra, ...mood.quotes];
  const cutout = useCutout(mood.image);
  const [webgl, setWebgl] = useState(null);
  const [calm, setCalm] = useState(false);
  const [quote, setQuote] = useState(0);
  const [tapCount, setTapCount] = useState(0);
  const pointerRef = useRef({ x: 0, y: 0 });
  const tapRef = useRef(-10_000);
  const downRef = useRef(null);

  useEffect(() => {
    setWebgl(hasWebGL());
    setCalm(window.matchMedia('(prefers-reduced-motion: reduce)').matches);
  }, []);
  useEffect(() => setQuote(0), [moodName]);

  function track(event) {
    if (calm) return;
    const box = event.currentTarget.getBoundingClientRect();
    pointerRef.current = {
      x: Math.max(-1, Math.min(1, ((event.clientX - box.left) / box.width) * 2 - 1)),
      y: Math.max(-1, Math.min(1, ((event.clientY - box.top) / box.height) * 2 - 1)),
    };
  }
  const release = () => {
    pointerRef.current = { x: 0, y: 0 };
    downRef.current = null;
  };

  function tap() {
    tapRef.current = performance.now();
    setTapCount((count) => count + 1);
    setQuote((index) => (index + 1) % quotes.length);
  }

  const flat = cutout && <FlatCat cutout={cutout} label={mood.label} tapCount={tapCount} />;

  return (
    <div className="relative lg:min-h-0 lg:flex-1">
      <p
        key={`${moodName}-${quote}`}
        aria-live="polite"
        className="bubble pointer-events-none absolute top-3 left-3 z-10 max-w-[calc(100%-1.5rem)] rounded-2xl rounded-bl-sm bg-white/95 px-3 py-2 text-sm font-bold shadow-clay"
      >
        {quotes[quote % quotes.length]}
      </p>
      <div
        role="button"
        tabIndex={0}
        aria-label={`${mood.label}. Chạm để nghe lời động viên`}
        className="mascot-hit h-[290px] cursor-pointer touch-pan-y select-none sm:h-[340px] lg:h-full"
        onPointerDown={(event) => {
          downRef.current = { x: event.clientX, y: event.clientY };
          track(event);
        }}
        onPointerMove={track}
        onPointerUp={(event) => {
          const start = downRef.current;
          if (start && Math.hypot(event.clientX - start.x, event.clientY - start.y) < 10) tap();
          if (event.pointerType !== 'mouse') release();
        }}
        onPointerLeave={release}
        onPointerCancel={release}
        onKeyDown={(event) => {
          if (event.key === 'Enter' || event.key === ' ') {
            event.preventDefault();
            tap();
          }
        }}
      >
        {!cutout || webgl === null ? (
          <div className="skeleton mx-auto mt-16 size-40 rounded-full" />
        ) : webgl ? (
          <SceneBoundary fallback={flat}>
            <MascotScene
              cutout={cutout}
              mood={mood}
              pointerRef={pointerRef}
              tapRef={tapRef}
              calm={calm}
              onContextLost={() => setWebgl(false)}
            />
          </SceneBoundary>
        ) : (
          flat
        )}
      </div>
    </div>
  );
}
