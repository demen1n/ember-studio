// Ctrl+wheel and Ctrl+=, Ctrl+−, Ctrl+0 change the size of the code font in
// an editor, for all editors at once.
import { setCodeFont } from './fonts';
import { codeFontSize, getSettings } from './settings';

const inEditor = (t: EventTarget | null) => t instanceof Element && !!t.closest('.monaco-editor');

const step = (by: number) => {
  setCodeFont({ size: getSettings().codeFont.size + by });
};

const keys: Record<string, () => void> = {
  Equal: () => {
    step(1);
  },
  NumpadAdd: () => {
    step(1);
  },
  Minus: () => {
    step(-1);
  },
  NumpadSubtract: () => {
    step(-1);
  },
  Digit0: () => {
    setCodeFont({ size: codeFontSize.initial });
  },
};

const wheelStep = 50; // a touchpad sends many small moves, a wheel one of 100

export function initCodeZoom() {
  let moved = 0;
  const onWheel = (e: WheelEvent) => {
    if (!e.ctrlKey || !inEditor(e.target)) return;
    e.preventDefault(); // the WebView would zoom the whole window
    e.stopPropagation();
    if (Math.sign(e.deltaY) !== Math.sign(moved)) moved = 0;
    moved += e.deltaY;
    if (Math.abs(moved) < wheelStep) return;
    step(moved < 0 ? 1 : -1);
    moved = 0;
  };
  const onKey = (e: KeyboardEvent) => {
    if (!(e.ctrlKey || e.metaKey) || e.altKey || !inEditor(e.target)) return;
    const run = keys[e.code];
    if (!run) return;
    e.preventDefault();
    e.stopPropagation();
    run();
  };
  window.addEventListener('wheel', onWheel, { capture: true, passive: false });
  window.addEventListener('keydown', onKey, { capture: true });
}
