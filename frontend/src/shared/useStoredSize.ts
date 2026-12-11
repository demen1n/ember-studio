import { useEffect, useState } from 'react';

const clamp = (n: number, min: number, max: number) => Math.min(max, Math.max(min, n));

function read(key: string, initial: number): number {
  try {
    const v = Number(localStorage.getItem(`size:${key}`));
    return Number.isFinite(v) && v > 0 ? v : initial;
  } catch {
    return initial;
  }
}

// useStoredSize is a size in pixels kept between runs, within [min, max].
export function useStoredSize(
  key: string,
  initial: number,
  min: number,
  max: number,
): [number, (n: number) => void] {
  const [size, setSize] = useState(() => clamp(read(key, initial), min, max));
  useEffect(() => {
    try {
      localStorage.setItem(`size:${key}`, String(size));
    } catch {
      // storage is unavailable: the size lasts until the window closes
    }
  }, [key, size]);
  return [
    size,
    (n: number) => {
      setSize(clamp(Math.round(n), min, max));
    },
  ];
}

// useStoredFlag is an on/off setting kept between runs.
export function useStoredFlag(key: string, initial: boolean): [boolean, (v: boolean) => void] {
  const [on, setOn] = useState(() => {
    try {
      const v = localStorage.getItem(`flag:${key}`);
      return v === null ? initial : v === '1';
    } catch {
      return initial;
    }
  });
  useEffect(() => {
    try {
      localStorage.setItem(`flag:${key}`, on ? '1' : '0');
    } catch {
      // storage is unavailable: the setting lasts until the window closes
    }
  }, [key, on]);
  return [on, setOn];
}
