// The ticket page's small anchored panel: the pause note, the team list and the
// More menu. Kept local to these views rather than promoted to components/:
// the only other one — FiltersPopover — is a filter panel with its own
// draft/apply semantics, not a shell this could have reused.

import { useEffect, useRef, type ReactNode } from 'react';

/** The caller supplies the `relative` wrapper and the trigger. */
export function Popover({
  open,
  onClose,
  label,
  anchorRef,
  width = 260,
  side = 'right',
  children,
}: {
  open: boolean;
  onClose: () => void;
  label: string;
  /** The wrapper holding the trigger — excluded from the outside-click check,
   *  or a click on the trigger would close and re-open in the same gesture. */
  anchorRef: React.RefObject<HTMLElement | null>;
  width?: number;
  /** The edge of the wrapper it lines up with. */
  side?: 'left' | 'right';
  children: ReactNode;
}) {
  const panelRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      const t = e.target as Node;
      if (panelRef.current?.contains(t) || anchorRef.current?.contains(t)) return;
      onClose();
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        onClose();
      }
    };
    window.addEventListener('mousedown', onDown);
    window.addEventListener('keydown', onKey);
    return () => {
      window.removeEventListener('mousedown', onDown);
      window.removeEventListener('keydown', onKey);
    };
  }, [open, onClose, anchorRef]);

  // Focus the first control so the panel is usable from the keyboard alone,
  // and hand focus back to the trigger on close — same contract as Modal.
  const returnTo = useRef<HTMLElement | null>(null);
  useEffect(() => {
    if (!open) return;
    returnTo.current = document.activeElement as HTMLElement | null;
    const t = window.setTimeout(() => {
      panelRef.current?.querySelector<HTMLElement>('textarea, input, select, button:not([disabled])')?.focus();
    }, 0);
    return () => {
      window.clearTimeout(t);
      returnTo.current?.focus();
    };
  }, [open]);

  if (!open) return null;

  return (
    <div
      ref={panelRef}
      role="dialog"
      aria-label={label}
      className={`absolute ${side === 'left' ? 'left-0' : 'right-0'} mt-1 z-30 p-3 space-y-2 text-left`}
      style={{
        width,
        maxWidth: 'calc(100vw - 32px)',
        backgroundColor: 'var(--surface-bg)',
        color: 'var(--text-primary)',
        border: '1px solid var(--border-hairline)',
        borderRadius: 'var(--radius-md)',
        boxShadow: 'var(--shadow-popover)',
        transformOrigin: `top ${side}`,
        animation: 'bbs-popover-in var(--dur-fast) var(--ease-out)',
      }}
    >
      {children}
    </div>
  );
}
