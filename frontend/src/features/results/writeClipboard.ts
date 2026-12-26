import { ClipboardSetText } from '../../wailsjs/runtime/runtime';

// copyBoth puts the text and the HTML on the clipboard through a copy event.
// navigator.clipboard would do it too, but Chromium strips the styles that
// tell a spreadsheet what is text.
function copyBoth(text: string, html: string): boolean {
  let done = false;
  const fill = (e: ClipboardEvent) => {
    if (!e.clipboardData) return;
    e.preventDefault();
    e.stopImmediatePropagation();
    e.clipboardData.setData('text/plain', text);
    e.clipboardData.setData('text/html', html);
    done = true;
  };
  document.addEventListener('copy', fill, true);
  try {
    // eslint-disable-next-line @typescript-eslint/no-deprecated -- nothing else keeps the HTML as it is
    return document.execCommand('copy') && done;
  } finally {
    document.removeEventListener('copy', fill, true);
  }
}

// writeClipboard falls back to the text alone: the WebView refuses a copy
// event long after the click, when the rest of a result was read first.
export async function writeClipboard(text: string, html = ''): Promise<void> {
  if (html && copyBoth(text, html)) return;
  if (!(await ClipboardSetText(text))) throw new Error('буфер обмена недоступен');
}
