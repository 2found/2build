import { useContext, type ReactNode } from 'react';
import type { SnapshotWarning } from '../lib/data';
import { SubNav } from './Segmented';
import { SnapshotWarnings } from './SnapshotWarnings';

/** A page's head: its title, its actions and, inside an Area, the sub-views. */
export function TopBar({
  title,
  count,
  breadcrumb,
  actions,
  warnings,
}: {
  title: string;
  count?: number;
  breadcrumb?: ReactNode;
  actions?: ReactNode;
  /** Ticket dirs the snapshot walk could not read — rendered once, below the
   *  bar, so a missing ticket is announced rather than silently absent. */
  warnings?: SnapshotWarning[];
}) {
  const area = useContext(SubNav);
  return (
    <>
      <div className="pagehead">
        <div className="flex items-center gap-2 min-w-0">
          {breadcrumb ?? <h1 className="truncate">{area?.title ?? title}</h1>}
          {typeof count === 'number' && (
            <span className="font-mono" style={{ fontSize: 13, color: 'var(--text-muted)', fontVariantNumeric: 'tabular-nums' }}>
              · {count}
            </span>
          )}
        </div>
        <div className="pagehead-end">
          {actions && <div className="flex items-center gap-2">{actions}</div>}
          {area?.tabs}
        </div>
      </div>
      <SnapshotWarnings warnings={warnings} />
    </>
  );
}
