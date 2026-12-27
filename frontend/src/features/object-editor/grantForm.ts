import { api } from '../../wailsjs/go/models';

// Who may get privileges; everyone needs no name.
export const everyone = 'public';
export const granteeKinds: [string, string][] = [
  ['user', 'Пользователь'],
  ['role', 'Роль'],
  [everyone, 'Все (PUBLIC)'],
  ['procedure', 'Процедура'],
  ['function', 'Функция'],
  ['package', 'Пакет'],
  ['trigger', 'Триггер'],
  ['view', 'Представление'],
];

export interface GrantForm {
  kind: string;
  grantee: string;
  privileges: string[];
  option: boolean;
}

// newForm marks the only privilege there is.
export function newForm(allowed: string[]): GrantForm {
  return {
    kind: 'user',
    grantee: '',
    privileges: allowed.length === 1 ? allowed : [],
    option: false,
  };
}

export function toggled(list: string[], item: string): string[] {
  return list.includes(item) ? list.filter((x) => x !== item) : [...list, item];
}

export function complete(f: GrantForm): boolean {
  return f.privileges.length > 0 && (f.kind === everyone || f.grantee.trim() !== '');
}

// toInput gives the form to the core, where PUBLIC is a user.
export function toInput(f: GrantForm): api.GrantInput {
  const all = f.kind === everyone;
  return new api.GrantInput({
    ...f,
    kind: all ? 'user' : f.kind,
    grantee: all ? 'PUBLIC' : f.grantee,
  });
}
