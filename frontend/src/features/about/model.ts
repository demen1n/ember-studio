import type { api } from '../../wailsjs/go/models';

export type AboutInfo = Pick<api.About, 'version'> & {
  system: Pick<api.About['system'], 'os' | 'arch' | 'go' | 'webView'>;
};

// aboutRows are the facts a report of a fault needs. Nothing in them is about
// the user or the databases.
export function aboutRows({ version, system }: AboutInfo): [name: string, value: string][] {
  const rows: [string, string][] = [
    ['Версия', version],
    ['Система', `${system.os}, ${system.arch}`],
    ['WebView2', system.webView],
    ['Go', system.go],
  ];
  return rows.filter(([, value]) => value !== '');
}

export const aboutText = (info: AboutInfo) =>
  ['Ember Studio', ...aboutRows(info).map(([name, value]) => `${name}: ${value}`)].join('\n');

export type UpdateInfo = Pick<api.UpdateCheck, 'latest' | 'newer' | 'known'>;

export function updateText({ latest, newer, known }: UpdateInfo) {
  if (!known) return `Последняя версия: ${latest}. У этой сборки нет номера, сравнить не с чем.`;
  return newer ? `Вышла версия ${latest}.` : 'У вас последняя версия.';
}
