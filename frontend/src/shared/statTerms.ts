// Counters of the server's work keep their Firebird names, as in MON$
// tables and isql, everywhere they show: analysis, history, monitoring and
// the line under a result. What each one means is in its hint.

export type StatKey =
  | 'fetches'
  | 'reads'
  | 'marks'
  | 'writes'
  | 'idxReads'
  | 'seqReads'
  | 'inserts'
  | 'updates'
  | 'deletes'
  | 'backouts'
  | 'purges'
  | 'expunges';

export interface StatTerm {
  title: string; // a column header or a label
  word: string; // the same name inside a line of text
  hint: string;
}

const term = (title: string, hint: string): StatTerm => ({
  title,
  word: title.toLowerCase(),
  hint,
});

export const statTerms: Record<StatKey, StatTerm> = {
  fetches: term('Fetches', 'Обращений к страницам в кэше'),
  reads: term('Reads', 'Страниц прочитано с диска'),
  marks: term('Marks', 'Страниц изменено в кэше'),
  writes: term('Writes', 'Страниц записано на диск'),
  idxReads: term('Indexed', 'Записей прочитано по индексу'),
  seqReads: term('Natural', 'Записей прочитано без индекса, перебором таблицы'),
  inserts: term('Inserts', 'Записей добавлено'),
  updates: term('Updates', 'Записей изменено'),
  deletes: term('Deletes', 'Записей удалено'),
  backouts: term('Backouts', 'Версий записей убрано при отмене изменений: ошибка оператора, откат'),
  purges: term(
    'Purges',
    'Старых версий записей вычищено самим оператором. В SuperServer это обычно делает фоновый поток сервера, тогда здесь 0',
  ),
  expunges: term(
    'Expunges',
    'Ранее удалённых записей вычищено окончательно самим оператором. В SuperServer до версии 4 это тоже делает фоновый поток',
  ),
};
