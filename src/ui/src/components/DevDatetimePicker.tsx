import DatePicker from 'react-datepicker';
import 'react-datepicker/dist/react-datepicker.css';
import './dev-datetime-picker.css';

export function parseLocalDatetimeString(s: string): Date | null {
  const t = s.trim();
  if (!t) return null;
  const m = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})$/.exec(t);
  if (!m) return null;
  return new Date(+m[1], +m[2] - 1, +m[3], +m[4], +m[5]);
}

/** Ensures "from" ≤ "to" for created-at bounds; swaps when the user picks an inverted range. */
export function normalizeCreatedRange(from: string, to: string): { from: string; to: string } {
  const f = from.trim();
  const t = to.trim();
  if (!f || !t) return { from: f, to: t };
  const dFrom = parseLocalDatetimeString(f);
  const dTo = parseLocalDatetimeString(t);
  if (!dFrom || !dTo) return { from: f, to: t };
  if (dFrom.getTime() <= dTo.getTime()) return { from: f, to: t };
  return { from: t, to: f };
}

function dateToLocalDatetimeString(d: Date | null): string {
  if (!d) return '';
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

const inputClassName =
  'w-full bg-[#0d1117] border border-border rounded-md px-2 py-1.5 text-sm text-foreground focus:outline-none focus:border-caravela-teal transition-colors';

type Props = {
  id?: string;
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
};

/**
 * Replaces native `datetime-local` with a themed picker (native popups cannot be styled in Chromium).
 */
export function DevDatetimePicker({ id, value, onChange, placeholder = 'Date & time' }: Props) {
  return (
    <div className="caravela-datetime-field">
    <DatePicker
      id={id}
      selected={parseLocalDatetimeString(value)}
      onChange={(d: Date | null) => onChange(dateToLocalDatetimeString(d))}
      showTimeSelect
      timeIntervals={1}
      timeCaption="Time"
      dateFormat="yyyy-MM-dd HH:mm"
      placeholderText={placeholder}
      isClearable
      shouldCloseOnSelect={false}
      /* Render popper in document.body so parent overflow:hidden (e.g. DevMode) cannot clip it */
      portalId="caravela-datepicker-root"
      popperClassName="caravela-datepicker-popper"
      className={inputClassName}
      wrapperClassName="w-full"
    />
    </div>
  );
}
