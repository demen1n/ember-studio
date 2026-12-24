import { createContext } from 'react';

// Visible tells the views of a tab whether it is on the screen: a hidden one
// puts off its reads.
export const Visible = createContext(true);
