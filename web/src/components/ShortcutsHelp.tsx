import { Kbd } from './Kbd';
import { Segmented } from './Segmented';
import { BUCKET_LABEL, BUCKET_ORDER } from '../lib/priority';
import { formatDate } from '../lib/format';
import { chooseLocale, LANGUAGES, useLocale } from '../lib/locale';

interface ShortcutsHelpProps {
  open: boolean;
  onClose: () => void;
  version?: string;
  /** When the server last answered. */
  seenAt?: number;
}

const go = (key: string) => <><Kbd>G</Kbd> <Kbd>{key}</Kbd></>;

const BINDINGS: { keys: React.ReactNode; desc: string }[] = [
  { keys: <><Kbd>Cmd</Kbd>+<Kbd>K</Kbd></>, desc: 'Open command palette' },
  { keys: <><Kbd>?</Kbd></>,                desc: 'Toggle this help overlay' },
  { keys: <><Kbd>Esc</Kbd></>,              desc: 'Close overlay or palette' },
  { keys: go('H'), desc: 'Go to Factory' },
  { keys: go('L'), desc: 'Go to Factory (was Live)' },
  { keys: go('N'), desc: 'Go to what needs you' },
  { keys: go('F'), desc: 'Go to Teams' },
  { keys: go('T'), desc: 'Go to Tickets' },
  { keys: go('P'), desc: 'Go to Plan' },
  { keys: go('I'), desc: 'Go to Milestones' },
  { keys: go('C'), desc: 'Go to Company numbers' },
  { keys: go('A'), desc: 'Go to Skill numbers' },
  { keys: go('M'), desc: 'Go to the ticket log' },
  { keys: go('D'), desc: 'Go to the decision log' },
  { keys: go('S'), desc: 'Go to the skill log' },
  { keys: <><Kbd>J</Kbd> / <Kbd>K</Kbd></>, desc: 'Move row focus down / up' },
  { keys: <><Kbd>↵</Kbd></>,                desc: 'Activate focused row' },
];

/** The version and the age of the data, as the old sidebar showed them. */
export function VersionLine({ version, seenAt }: { version?: string; seenAt?: number }) {
  // `unknown` is the server saying it could not resolve its own version —
  // prefixing it with `v` made that read as a version string called "unknown".
  const shown = !version ? '' : version === 'unknown' ? 'version unknown · ' : `v${version} · `;
  return (
    <p className="text-xs" style={{ color: 'var(--text-muted)' }}>
      {shown}data as of {formatDate(seenAt ? new Date(seenAt).toISOString() : null)}
    </p>
  );
}

export function ShortcutsHelp({ open, onClose, version, seenAt }: ShortcutsHelpProps) {
  const locale = useLocale();
  if (!open) return null;
  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Keyboard shortcuts"
      className="fixed inset-0 z-50 flex items-center justify-center p-4"
      style={{ backgroundColor: 'var(--surface-overlay)' }}
      onClick={onClose}
    >
      <div
        className="rounded-lg shadow-xl max-w-lg w-full p-6 overflow-y-auto"
        style={{
          maxHeight: 'calc(100dvh - 32px)',
          backgroundColor: 'var(--surface-card)',
          color: 'var(--text-primary)',
          border: '2px solid var(--ink)',
        }}
        onClick={e => e.stopPropagation()}
      >
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-semibold">Keyboard shortcuts</h2>
          <button
            type="button"
            onClick={onClose}
            className="text-sm px-2 py-1 rounded"
            style={{ color: 'var(--text-muted)' }}
            aria-label="Close"
          >
            <Kbd>Esc</Kbd>
          </button>
        </div>

        <ul className="space-y-1.5 mb-6">
          {BINDINGS.map((b, i) => (
            <li key={i} className="flex items-center justify-between text-sm">
              <span style={{ color: 'var(--text-secondary)' }}>{b.desc}</span>
              <span className="flex items-center gap-1">{b.keys}</span>
            </li>
          ))}
        </ul>

        <div>
          <h3 className="text-sm font-semibold mb-2" style={{ color: 'var(--text-secondary)' }}>
            Status buckets
          </h3>
          <ul className="grid grid-cols-2 gap-1.5 text-xs">
            {BUCKET_ORDER.map(b => (
              <li key={b} className="flex items-center gap-2">
                <span
                  className="inline-block w-3 h-3 rounded-full"
                  style={{ backgroundColor: `var(--status-${b}-text)` }}
                  aria-hidden="true"
                />
                <span style={{ color: 'var(--text-secondary)' }}>{BUCKET_LABEL[b]}</span>
              </li>
            ))}
          </ul>
        </div>

        <div className="mt-5 flex items-center justify-between gap-3">
          <span className="text-sm" style={{ color: 'var(--text-secondary)' }}>Factory floor language</span>
          <Segmented label="Factory floor language" value={locale} items={LANGUAGES} onSelect={key => chooseLocale(key === 'vi' ? 'vi' : 'en')} />
        </div>

        {version !== undefined && <div className="mt-4 pt-3" style={{ borderTop: '1px solid var(--border-hairline)' }}><VersionLine version={version} seenAt={seenAt} /></div>}
      </div>
    </div>
  );
}
