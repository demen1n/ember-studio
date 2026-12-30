import { type RefObject, useEffect, useState } from 'react';

const none = { left: false, right: false };

// useOverflow tells on which sides a scrolled strip hides something.
export function useOverflow(strip: RefObject<HTMLElement | null>) {
  const [hidden, setHidden] = useState(none);
  useEffect(() => {
    const el = strip.current;
    if (!el) return;
    const measure = () => {
      const left = el.scrollLeft > 1; // the scale of the screen gives fractions
      const right = el.scrollLeft + el.clientWidth < el.scrollWidth - 1;
      setHidden((h) => (h.left === left && h.right === right ? h : { left, right }));
    };
    const size = new ResizeObserver(measure);
    size.observe(el);
    // Tabs come, go and change their titles; the query tabs are drawn by
    // another component.
    const content = new MutationObserver(measure);
    content.observe(el, { childList: true, subtree: true, characterData: true });
    el.addEventListener('scroll', measure, { passive: true });
    return () => {
      size.disconnect();
      content.disconnect();
      el.removeEventListener('scroll', measure);
    };
  }, [strip]);
  return hidden;
}
