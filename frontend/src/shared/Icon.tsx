// Icons of the interface: one 16 px grid, one line width, the colour of the
// text around. Drawn here, so there is no icon package.
const paths = {
  play: <path d="M4.5 2.8v10.4l8.5-5.2z" fill="currentColor" strokeLinejoin="round" />,
  script: (
    <>
      <path d="M2.5 3.5v9l5-4.5z" fill="currentColor" strokeLinejoin="round" />
      <path d="M8.5 3.5v9l5-4.5z" fill="currentColor" strokeLinejoin="round" />
    </>
  ),
  stop: <rect x="4" y="4" width="8" height="8" rx="1" fill="currentColor" />,
  prepare: <path d="M2.5 4h7M2.5 8h4M2.5 12h4M9 10.8l2 2 3.5-4.3" />,
  debug: (
    <>
      <path d="M2.8 8.5a4.7 4.7 0 0 1 9-1.8M12.5 3.2v3.9H8.6" />
      <circle cx="7.6" cy="12" r="1.4" fill="currentColor" />
    </>
  ),
  commit: <path d="M3 8.5l3.3 3.3L13 4.8" />,
  rollback: <path d="M5.8 3L3 5.8l2.8 2.8M3.3 5.8h5.9a3.6 3.6 0 0 1 0 7.2H6" />,
  download: <path d="M8 2.5v7.3M5 7l3 3 3-3M3 13.2h10" />,
  history: <path d="M3 3v3h3M3.2 6A5.3 5.3 0 1 1 2.7 8.5M8 5.5V8.3l2 1.3" />,
  search: <path d="M11 7a4 4 0 1 1-8 0 4 4 0 0 1 8 0zM10 10l3.5 3.5" />,
  compare: <path d="M2.5 5.5h10M10 3l2.5 2.5L10 8M13.5 10.5h-10M6 8l-2.5 2.5L6 13" />,
  activity: <path d="M1.8 8.5h2.7L6.5 3.5l3 9 2-4h2.7" />,
  refresh: <path d="M13 3v3.2H9.8M12.8 6.2A5.2 5.2 0 1 0 13.2 8.8" />,
  star: <path d="m8 1.8 1.9 3.9 4.3.6-3.1 3 .7 4.3L8 11.6l-3.8 2 .7-4.3-3.1-3 4.3-.6z" />,
  lock: (
    <>
      <rect x="3.5" y="7" width="9" height="6.5" rx="1" />
      <path d="M5.5 7V5a2.5 2.5 0 0 1 5 0v2" />
    </>
  ),
  eject: <path d="M8 3l4.8 6H3.2zM3.2 12.5h9.6" strokeLinejoin="round" />,
  plus: <path d="M8 3.5v9M3.5 8h9" />,
  close: <path d="M4.5 4.5l7 7M11.5 4.5l-7 7" />,
  edit: <path d="M10.5 3l2.5 2.5-7 7-3 .5.5-3z" strokeLinejoin="round" />,
  right: <path d="M6.3 4.8L9.5 8l-3.2 3.2" />,
  down: <path d="M4.8 6.3L8 9.5l3.2-3.2" />,
  up: <path d="M4.8 9.7L8 6.5l3.2 3.2" />,
  more: (
    <g fill="currentColor" stroke="none">
      <circle cx="3.5" cy="8" r="1.2" />
      <circle cx="8" cy="8" r="1.2" />
      <circle cx="12.5" cy="8" r="1.2" />
    </g>
  ),
  sidebar: <path d="M2.5 3h11v10h-11zM6.3 3v10" strokeLinejoin="round" />,
  left: <path d="M9.7 4.8L6.5 8l3.2 3.2" />,
  open: <path d="M2.5 12.5v-9h3.7l1.5 1.8h5.8v7.2z" strokeLinejoin="round" />,
  settings: (
    <>
      <path d="M2.5 5h5M11.5 5h2M2.5 11h2M8.5 11h5" />
      <circle cx="9.5" cy="5" r="1.8" />
      <circle cx="6.5" cy="11" r="1.8" />
    </>
  ),
  logs: <path d="M3 3.5h10M3 6.5h7M3 9.5h10M3 12.5h5" />,
  grip: (
    <g fill="currentColor" stroke="none">
      <circle cx="6" cy="4" r="1" />
      <circle cx="10" cy="4" r="1" />
      <circle cx="6" cy="8" r="1" />
      <circle cx="10" cy="8" r="1" />
      <circle cx="6" cy="12" r="1" />
      <circle cx="10" cy="12" r="1" />
    </g>
  ),
  // kinds of documents and of database objects
  file: <path d="M4 2.5h5l3 3v8H4zM6.3 8h3.4M6.3 10.7h3.4" strokeLinejoin="round" />,
  sql: <path d="M5 4.5L2 8l3 3.5M11 4.5L14 8l-3 3.5M9 3.5l-2 9" />,
  domain: <path d="M2.5 8l5.5-5.5h5v5L7.5 13zM10.3 5.7h.01" strokeLinejoin="round" />,
  table: <path d="M2.5 3h11v10h-11zM2.5 6.3h11M6.5 6.3V13" strokeLinejoin="round" />,
  view: (
    <>
      <path d="M1.8 8S4 3.8 8 3.8 14.2 8 14.2 8 12 12.2 8 12.2 1.8 8 1.8 8z" />
      <circle cx="8" cy="8" r="1.8" />
    </>
  ),
  procedure: <path d="M3 3l3 3-3 3M8 9.5h5M3 13h10" />,
  function: <path d="M11.5 3.5c-2-1-3.2 0-3.5 2L7 11c-.3 1.8-1.3 2.5-3 1.8M5 7h5.5" />,
  package: <path d="M8 2l5.5 3v6L8 14l-5.5-3V5zM2.5 5L8 8l5.5-3M8 8v6" strokeLinejoin="round" />,
  trigger: <path d="M9 2L3.5 9H8l-1 5 5.5-7H8z" strokeLinejoin="round" />,
  sequence: <path d="M2.5 12.5h3.7V9h3.6V5.5h3.7" />,
  exception: <path d="M8 2.8l6 10.4H2zM8 6.8v3M8 11.5v.01" strokeLinejoin="round" />,
  index: <path d="M3 3.5h4M3 7h6M3 10.5h3M11.5 3v9.5M9.5 10.5l2 2 2-2" />,
  role: (
    <>
      <circle cx="8" cy="5.5" r="2.5" />
      <path d="M3 13.2c.4-2.6 2.3-3.8 5-3.8s4.6 1.2 5 3.8" />
    </>
  ),
};

export type IconName = keyof typeof paths;

// sized follows the scale of the interface.
const sized = (n: number) => {
  const side = `calc(var(--px) * ${String(n)})`;
  return { width: side, height: side };
};

export function Icon({ name, size = 16 }: { name: IconName; size?: number }) {
  return (
    <svg
      className="icon-svg"
      style={sized(size)}
      viewBox="0 0 16 16"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.4"
      strokeLinecap="round"
      aria-hidden="true"
    >
      {paths[name]}
    </svg>
  );
}

// Mark is the logo: a flame cut into the disks of a database. The app icon
// and docs/logo.svg are the same drawing, with the gaps cut out instead of
// drawn in the colour of the bar.
export function Mark({ size = 18 }: { size?: number }) {
  return (
    <svg className="mark" style={sized(size)} viewBox="0 0 24 24" aria-hidden="true">
      <path
        className="mark-flame"
        d="M12.8 1c.400 4 7.2 6.6 7.2 13.5a8 8 0 0 1-16 0c0-3.4 1.8-5.6 3.4-7.3.300 1.6.800 2.6 1.9 3.2.100-3.8.800-6.8 3.5-9.4z"
      />
      <path className="mark-gap" d="M2 12.2c4 2.6 16 2.6 20 0M2 17.2c4 2.6 16 2.6 20 0" />
    </svg>
  );
}
