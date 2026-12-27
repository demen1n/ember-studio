import { createContext, useContext } from 'react';

import type { api } from '../../wailsjs/go/models';

// Action is a change of an object: its script is shown before it runs.
export interface Action {
  question: string;
  run: string; // the button
  empty?: string; // when there is nothing to do
  plan: () => Promise<api.ObjectPlan>;
}

export type Ask = (action: Action) => void;

// ObjectActions gives the views of a connection the dialog of its workspace.
// The views read the result by themselves: metadata reload after a change.
export const ObjectActions = createContext<Ask>(() => undefined);

export const useObjectActions = () => useContext(ObjectActions);
