/* The floor: what needs you, who is on shift, and the factory cut open from the side. */
import { useLayoutEffect, useRef, useState } from 'react';
import { Roof, Sign } from './art';
import { Base } from './Base';
import { useFx } from './context';
import { Crew } from './Crew';
import { Gate } from './Gate';
import { layout } from './layout';
import { Needs } from './Needs';
import { Packages } from './Packages';
import { Room } from './Room';
import { workerState } from './state';

const BASE_H = 138;

interface Props { width: number; height: number; rove: string; setRove: (key: string) => void }

function Building({ width, height, rove, setRove }: Props) {
  const { t, snapshot, now, live } = useFx();
  const box = useRef<HTMLDivElement>(null), base = useRef<HTMLDivElement>(null);
  const [w, setW] = useState(0), [baseH, setBaseH] = useState(BASE_H - 2);
  const narrow = width < 620;

  useLayoutEffect(() => {
    const measure = () => {
      /* before the box has a size, what the frame says it should be */
      setW(last => Math.floor(box.current?.clientWidth || last || (width >= 1000 ? width - 388 : width - 32)));
      if (base.current?.offsetHeight) setBaseH(base.current.offsetHeight);
    };
    measure();
    if (typeof ResizeObserver === 'undefined') return;
    const observer = new ResizeObserver(measure);
    observer.observe(box.current!);
    observer.observe(base.current!);
    return () => observer.disconnect();
  }, [width]);

  const plan = layout(snapshot.factory.stages, snapshot.factory.gates, Math.max(w, 280), height);
  const awake = live && snapshot.workers.some(x => workerState(x, now) === 'acting');
  const half = plan.roofH - 6;
  const rooms = plan.cells.map(c => (c.type === 'room' ? c.stage.id : `gate:${c.gate.id}`));
  const current = rooms.includes(rove) ? rove : rooms[0];
  const gated = new Set(plan.cells.filter(c => c.type === 'gate').map(c => c.stage.id));

  return (
    <div ref={box} className={`fx-building${awake ? ' is-awake' : ''}`} style={{ height: narrow ? plan.bottom + baseH : plan.bottom + Math.max(BASE_H, baseH + 2) }}>
      {w > 0 && <>
        <div className="fx-chimney" style={{ right: Math.max(26, w * .07), height: half }} aria-hidden="true">{awake && <><i /><i /><i /></>}</div>
        <div className="fx-roofbox" aria-hidden="true"><Roof width={w} height={half} /></div>
        <div className="fx-signbox"><Sign height={narrow ? 26 : 36} /><span>{t.l(snapshot.factory.name)}</span></div>
        <div className="fx-shell" style={{ top: plan.roofH - 8, bottom: 0 }} aria-hidden="true" />
        {[...Array(plan.rows - 1).keys()].map(i => (
          <div key={i} className="fx-return" style={{ top: plan.roofH + (i + 1) * plan.H + i * plan.slab, height: plan.slab }} aria-hidden="true">
            {[0, 1, 2].map(n => <svg key={n} viewBox="0 0 20 14"><path d="M8 2L2 7l6 5M18 2l-6 5 6 5" /></svg>)}
          </div>
        ))}
        <ol className="fx-rooms" aria-label={t('floor')}>
          {plan.cells.map((c, i) => (c.type === 'room'
            ? <Room key={rooms[i]} cell={c} gated={gated.has(c.stage.id)} width={width} tabStop={current === rooms[i]} onFocus={() => setRove(rooms[i])} />
            : <Gate key={rooms[i]} cell={c} width={width} tabStop={current === rooms[i]} onFocus={() => setRove(rooms[i])} />))}
        </ol>
        <Packages plan={plan} width={width} />
      </>}
      <div ref={base} className={`fx-base${snapshot.upkeep ? '' : ' no-up'}${!narrow && w < 680 ? ' is-slim' : ''}`} style={{ top: plan.bottom - (narrow ? 0 : 6) }}><Base /></div>
    </div>
  );
}

export function Floor(props: Props) {
  const { width } = props;
  return (
    <div className="fx-main">
      <div className="fx-sky" aria-hidden="true">
        <svg viewBox="0 0 1200 160" preserveAspectRatio="xMidYMax slice"><path d="M0 160V112h60V84h34v28h70V70h16V40h8v30h16v42h90V94l40-18v18l40-18v18l40-18v36h120v-26h44v26h70V88h20V52h10v36h20v24h90l60-22 60 22h110V80h40v32h72v48z" /></svg>
      </div>
      <div className="fx-side"><Needs width={width} />{width >= 1000 && <Crew />}</div>
      <div className="fx-scene"><Building {...props} /></div>
    </div>
  );
}
