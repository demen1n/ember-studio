import { useId } from 'react';

import { bundledFont, isInstalled } from '../../app/fonts';

interface FontFamilyFieldProps {
  value: string;
  fonts: string[]; // to suggest
  onChange: (family: string) => void;
}

// FontFamilyField takes the name of any installed font, or a list as in CSS.
export function FontFamilyField({ value, fonts, onChange }: FontFamilyFieldProps) {
  const list = useId();
  const first =
    value
      .split(',', 1)[0]
      ?.trim()
      .replace(/^["']|["']$/g, '') ?? '';
  const missing = first !== '' && !isInstalled(first);
  return (
    <>
      <input
        list={list}
        placeholder={bundledFont}
        value={value}
        onChange={(e) => {
          onChange(e.target.value);
        }}
      />
      <datalist id={list}>
        {fonts.map((f) => (
          <option key={f} value={f} />
        ))}
      </datalist>
      {missing && (
        <span className="muted">В системе нет шрифта «{first}»: показывается запасной</span>
      )}
    </>
  );
}
