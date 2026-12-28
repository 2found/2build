/* The floor: what needs you, who is on shift, and the factory cut open from the side. */
import { useLayoutEffect, useRef, useState } from 'react';
import { Sign, Sprite } from './art';
import { Base } from './Base';
import { useFx } from './context';
import { Crew } from './Crew';
import { Gate } from './Gate';
import { layout } from './layout';
import { Needs } from './Needs';
import { Packages } from './Packages';
import { Room } from './Room';
import { workerState } from './state';

const BASE_H = 138, PLINTH = 24;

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
  const half = narrow ? 40 : 60, tooth = w / Math.max(3, Math.round(w / 118));      // the roof, and one saw tooth of it
  const rooms = plan.cells.map(c => (c.type === 'room' ? c.stage.id : `gate:${c.gate.id}`));
  const current = rooms.includes(rove) ? rove : rooms[0];
  const gated = new Set(plan.cells.filter(c => c.type === 'gate').map(c => c.stage.id));

  return (
    <div ref={box} className={`fx-building${awake ? ' is-awake' : ''}`} style={{ height: plan.bottom + (narrow ? baseH : Math.max(BASE_H, baseH + 2)) + PLINTH }}>
      {w > 0 && <>
        <div className="fx-chimney" style={{ right: w * .075 }} aria-hidden="true"><Sprite name="chimney" />{awake && <><i /><i /><i /></>}</div>
        <div className="fx-shell" style={{ top: half - 6 }} aria-hidden="true" />
        <div className="fx-roof fx-s-roof" style={{ height: half, backgroundSize: `${tooth}px 100%` }} aria-hidden="true" />
        {awake && <div className="fx-roof is-on fx-s-roof-on" style={{ height: half, backgroundSize: `${tooth}px 100%` }} aria-hidden="true" />}
        <div className="fx-signbox" style={{ top: half - 6 }}><span className="fx-roofsign"><Sign /></span><span className="fx-name">{t.l(snapshot.factory.name)}</span></div>
        {[...Array(plan.rows - 1).keys()].map(i => (
          <div key={i} className="fx-return fx-s-belt" style={{ top: plan.roofH + (i + 1) * plan.H + i * plan.slab + 1, height: plan.slab - 2 }} aria-hidden="true">
            {(narrow ? [0, 1] : [0, 1, 2]).map(n => <svg key={n} viewBox="0 0 26 14"><path d="M10 2L4 7l6 5M21 2l-6 5 6 5" /></svg>)}
          </div>
        ))}
        <ol className="fx-rooms" aria-label={t('floor')}>
          {plan.cells.map((c, i) => (c.type === 'room'
            ? <Room key={rooms[i]} cell={c} gated={gated.has(c.stage.id)} width={width} tabStop={current === rooms[i]} onFocus={() => setRove(rooms[i])} />
            : <Gate key={rooms[i]} cell={c} width={width} tabStop={current === rooms[i]} onFocus={() => setRove(rooms[i])} />))}
        </ol>
        <Packages plan={plan} width={width} />
      </>}
      <div className="fx-plinth fx-s-plinth" aria-hidden="true" />
      <div ref={base} className={`fx-base${snapshot.upkeep ? '' : ' no-up'}${!narrow && w < 680 ? ' is-slim' : ''}`} style={{ top: plan.bottom - (narrow ? 0 : 6) }}><Base /></div>
    </div>
  );
}

export function Floor(props: Props) {
  const { width } = props;
  return (
    <div className="fx-main">
      <div className="fx-sky" aria-hidden="true">
        <svg viewBox="0 0 1200 190" preserveAspectRatio="xMidYMax slice">
          <path className="fx-far" d="M0 190V120c80-30 150-34 240-6s150 10 250-18 190-22 280 6 160 22 240-6 130-20 190-8v102z" />
          <path className="fx-near" d="M0 190v-46h60v-20h34v20h60V96h12V62h9v34h14v44h90v-30l40-16v16l40-16v16l40-16v46h120v-24h44v24h60v-46h18V72h10v30h18v24h90l60-20 60 20h110v-40h40v28h72v66z" />
        </svg>
      </div>
      <div className="fx-side"><Needs width={width} />{width >= 1000 && <Crew />}</div>
      <div className="fx-scene"><Building {...props} /></div>
    </div>
  );
}
