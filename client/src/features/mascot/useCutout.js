'use client';

import { useEffect, useState } from 'react';
import { depthFromAlpha } from './depth';

const SIZE = 768;
const cache = new Map();

function newCanvas() {
  const canvas = document.createElement('canvas');
  canvas.width = SIZE;
  canvas.height = SIZE;
  return canvas;
}

// Drawn when a picture is missing, so the stage never shows a broken image.
function placeholderCat() {
  const canvas = newCanvas();
  const ctx = canvas.getContext('2d');
  const blob = (color, x, y, rx, ry) => {
    ctx.fillStyle = color;
    ctx.beginPath();
    ctx.ellipse(x, y, rx, ry, 0, 0, Math.PI * 2);
    ctx.fill();
  };
  const ear = (color, x, tip) => {
    ctx.fillStyle = color;
    ctx.beginPath();
    ctx.moveTo(x - 80, 270);
    ctx.quadraticCurveTo(tip, 70, x + 80, 270);
    ctx.fill();
  };
  ear('#f2cb62', 280, 240);
  ear('#a8714a', 488, 528);
  blob('#fffaf4', 384, 520, 220, 200);
  blob('#fffaf4', 384, 330, 200, 155);
  blob('#f8bbd0', 270, 370, 34, 22);
  blob('#f8bbd0', 498, 370, 34, 22);
  blob('#5d4037', 316, 320, 18, 22);
  blob('#5d4037', 452, 320, 18, 22);
  ctx.strokeStyle = '#5d4037';
  ctx.lineWidth = 9;
  ctx.lineCap = 'round';
  ctx.beginPath();
  ctx.arc(364, 370, 20, 0, Math.PI);
  ctx.arc(404, 370, 20, 0, Math.PI);
  ctx.stroke();
  blob('#fffaf4', 255, 690, 70, 42);
  blob('#fffaf4', 513, 690, 70, 42);
  return canvas;
}

function finish(canvas, ctx) {
  const pixels = ctx.getImageData(0, 0, SIZE, SIZE);
  return { canvas, depth: depthFromAlpha(pixels) };
}

function load(src) {
  if (!cache.has(src)) {
    cache.set(
      src,
      new Promise((resolve) => {
        const image = new Image();
        image.onload = () => {
          const canvas = newCanvas();
          const ctx = canvas.getContext('2d', { willReadFrequently: true });
          ctx.drawImage(image, 0, 0, SIZE, SIZE);
          resolve(finish(canvas, ctx));
        };
        image.onerror = () => {
          cache.delete(src); // retry next time
          const canvas = placeholderCat();
          resolve(finish(canvas, canvas.getContext('2d')));
        };
        image.src = src;
      }),
    );
  }
  return cache.get(src);
}

/** Returns { src, canvas, depth } for a mascot picture, or null while loading. */
export function useCutout(src) {
  const [cutout, setCutout] = useState(null);

  useEffect(() => {
    let active = true;
    load(src).then((result) => active && setCutout({ src, ...result }));
    return () => {
      active = false;
    };
  }, [src]);

  return cutout; // keeps the previous picture while the next one loads
}
