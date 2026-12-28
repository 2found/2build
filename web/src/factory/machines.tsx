/* The machine of each room: which picture, and where it stands. */
import { memo } from 'react';
import { Rack, Sprite } from './art';

/* width of a machine's picture; every one is 172 high. A kind nobody rendered gets the generic one. */
const FRAME: Record<string, number> = { brief: 144, design: 144, plan: 144, build: 320, join: 200, inspect: 200, test: 200, ship: 260, generic: 200 };
const HIGH = 172;
const TRUCK = { cols: 5, rows: 3 };

export interface Place { left: number; width: number; height: number }

/** Where the machine stands in a room `w` wide with `h` above its belt: left in a narrow one, so whoever works there does not hide it. */
export function place(kind: string, w: number, h: number): Place {
  const frame = FRAME[kind] ?? FRAME.generic, ship = kind === 'ship';
  const k = Math.min(h / HIGH, (w + (ship ? 14 : -2)) / frame, 1.2), width = frame * k;
  return { left: ship ? w - width + 6 : frame === 144 ? 1 : (w - width) / 2, width, height: HIGH * k };
}

export const Machine = memo(function Machine({ kind, shipped = 0 }: { kind: string; shipped?: number }) {
  const name = kind in FRAME ? kind : 'generic';
  return <>
    <span className="fx-shade"><Sprite name={`m-${name}-sh`} /></span>
    <Sprite name={`m-${name}`} />
    {name === 'build' && <i className="fx-slide"><Sprite name="m-build-arm" /></i>}
    {name === 'ship' && <span className="fx-truck">{[...Array(TRUCK.rows).keys()].map(row => {
      const boxes = Math.min(TRUCK.cols, shipped - row * TRUCK.cols);
      return boxes > 0 && <i key={row} className="fx-load fx-s-load" style={{ bottom: `${row * 33.3}%`, width: `${boxes * 100 / TRUCK.cols}%`, backgroundSize: `${100 / boxes}% 100%` }} />;
    })}</span>}
  </>;
});

/** The part of it that glows while somebody works there. */
export const MachineOn = ({ kind }: { kind: string }) => <Sprite name={`m-${kind in FRAME ? kind : 'generic'}-on`} />;

/** A stage's machine, small, beside its name. */
export function Thumb({ kind }: { kind: string }) {
  if (kind === 'intake') return <span className="fx-thumb"><Rack n={0} width={44} height={50} /></span>;
  const { width, height } = place(kind, 64, 50);
  return <span className="fx-thumb"><i style={{ width, height }}><Machine kind={kind} /></i></span>;
}
