import { useEffect, useEffectEvent, useRef, useState } from 'react';

import { draftSaver } from '../features/workspace/useDocs';
import { errorText } from '../shared/errors';
import { report } from '../shared/report';
import { flushSettings } from './settings';
import { HoldClose, Quit } from '../wailsjs/go/api/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

// Question is what keeps the window open: work that closing would lose, or
// tabs that could not be saved.
type Question = { about: 'losses' } | { about: 'unsaved'; error: string };

const force = () => {
  Quit().catch((e: unknown) => {
    report('quit', e);
  });
};

// The core takes a window that does not answer for dead and closes it with
// the next attempt: it is told that the user is being asked.
const hold = () => {
  HoldClose().catch((e: unknown) => {
    report('hold close', e);
  });
};

// useQuit answers the core when the user closes the window: closes at once,
// or asks first when something would be lost.
export function useQuit(losing: boolean) {
  const [question, setQuestion] = useState<Question>();
  const [saving, setSaving] = useState(false);
  const attempt = useRef(0); // a cancelled one must not close the window

  // quit saves the tabs and closes the program, unless they are not saved.
  const quit = async () => {
    const mine = ++attempt.current;
    setSaving(true);
    const [errors] = await Promise.all([draftSaver.flush(), flushSettings()]);
    if (mine !== attempt.current) return;
    setSaving(false);
    if (errors.length === 0) {
      force();
      return;
    }
    setQuestion({ about: 'unsaved', error: errorText(errors[0]) });
    hold();
  };
  const accept = () => {
    quit().catch((e: unknown) => {
      report('quit', e);
    });
  };

  const onClosing = useEffectEvent(() => {
    if (!question && !losing) {
      accept();
      return;
    }
    if (!question) setQuestion({ about: 'losses' });
    hold();
  });
  useEffect(
    () =>
      EventsOn('app:closing', () => {
        onClosing();
      }),
    [],
  );

  return {
    question,
    saving,
    accept,
    force,
    cancel: () => {
      attempt.current++;
      setSaving(false);
      setQuestion(undefined);
    },
  };
}
