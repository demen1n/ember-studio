import { OpenPage } from '../../wailsjs/go/api/App';
import { report } from '../../shared/report';

// openPage shows a page of the project in the browser; the core has the
// addresses.
export function openPage(name: 'releases' | 'issue') {
  OpenPage(name).catch((e: unknown) => {
    report('open page', e);
  });
}
