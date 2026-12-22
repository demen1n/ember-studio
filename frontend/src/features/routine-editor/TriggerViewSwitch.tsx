import type { TriggerView } from '../../app/settings';

interface TriggerViewSwitchProps {
  view: TriggerView;
  disabled: boolean;
  onChange: (v: TriggerView) => void;
}

const views: { value: TriggerView; label: string; title: string }[] = [
  { value: 'text', label: 'Текст', title: 'Весь триггер одним оператором' },
  { value: 'form', label: 'Форма', title: 'Заголовок в полях, тело отдельно' },
];

// TriggerViewSwitch chooses how the trigger is edited.
export function TriggerViewSwitch({ view, disabled, onChange }: TriggerViewSwitchProps) {
  return (
    <span className="view-switch" role="group" aria-label="Вид триггера">
      {views.map((v) => (
        <button
          key={v.value}
          type="button"
          title={v.title}
          aria-pressed={view === v.value}
          disabled={disabled}
          onClick={() => {
            onChange(v.value);
          }}
        >
          {v.label}
        </button>
      ))}
    </span>
  );
}
