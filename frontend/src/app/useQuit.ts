import { useEffect, useEffectEvent, useState } from 'react';

import { draftSaver } from '../features/workspace/useDocs';
import { report } from '../shared/report';
import { flushSettings } from './settings';
import { HoldClose, Quit } from '../wailsjs/go/api/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

async function quit() {
  await Promise.all([draftSaver.flush(), flushSettings()]);
  await Quit();
}

export const quitNow = () => {
  quit().catch((e: unknown) => {
    report('quit', e);
  });
};

// useQuit answers the core when the user closes the window: closes at once,
// or asks first when something would be lost.
export function useQuit(losing: boolean) {
  const [asking, setAsking] = useState(false);

  const onClosing = useEffectEvent(() => {
    if (!losing) {
      quitNow();
      return;
    }
    setAsking(true);
    HoldClose().catch((e: unknown) => {
      report('hold close', e);
    });
  });
  useEffect(
    () =>
      EventsOn('app:closing', () => {
        onClosing();
      }),
    [],
  );

  return {
    asking,
    accept: quitNow,
    cancel: () => {
      setAsking(false);
    },
  };
}
