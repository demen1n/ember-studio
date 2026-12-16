import { Connections, Disconnect } from '../wailsjs/go/api/App';
import { report } from '../shared/report';

// reloadWindow starts the interface afresh. The connections live in the core
// and the new window would not know them: their transactions are rolled back.
export async function reloadWindow() {
  try {
    const open = await Connections();
    await Promise.allSettled(open.map((c) => Disconnect(c.id)));
  } catch (e) {
    report('reload', e);
  }
  window.location.reload();
}
