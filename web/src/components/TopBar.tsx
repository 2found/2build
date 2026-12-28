import { useContext, type ReactNode } from 'react';
import { SubNav } from './Segmented';

/** A page's head: its title, its actions and, inside an Area, the sub-views. */
export function TopBar({
  title,
  count,
  breadcrumb,
  actions,
}: {
  title: string;
  count?: number;
  breadcrumb?: ReactNode;
  actions?: ReactNode;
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
    </>
  );
}
