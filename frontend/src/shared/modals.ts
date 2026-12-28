// isModalOpen tells whether a dialog is on the screen. One of a tab that is
// not shown does not count.
export function isModalOpen(): boolean {
  return [...document.querySelectorAll('.modal-backdrop')].some(isShown);
}

export const isShown = (e: Element) => e.getClientRects().length > 0;

const focusable =
  'button, input, select, textarea, summary, a[href], [tabindex]:not([tabindex="-1"])';

export const focusables = (root: Element) =>
  [...root.querySelectorAll<HTMLElement>(focusable)].filter(
    (e) => !e.matches(':disabled') && e.tabIndex >= 0 && isShown(e),
  );

// nextFocus is the place Tab goes to in a list of n: from the last to the
// first and back. at is -1 when the focus is elsewhere. undefined leaves the
// step to the browser.
export function nextFocus(n: number, at: number, back: boolean): number | undefined {
  if (n === 0) return undefined;
  if (at < 0) return back ? n - 1 : 0;
  if (back) return at === 0 ? n - 1 : undefined;
  return at === n - 1 ? 0 : undefined;
}
