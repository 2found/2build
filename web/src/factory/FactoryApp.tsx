/* The unit's frame: tabs, connection, bars, the chosen view, the side panel. */
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, useSyncExternalStore, type CSSProperties, type KeyboardEvent } from 'react';
import { Icon } from './art';
import { Bars } from './Bars';
import { CONTRACT } from './contract';
import { FxContext, useActions, type Fx, type Target } from './context';
import { Floor } from './Floor';
import { words } from './i18n';
import { ListView } from './ListView';
import { RequestBar } from './RequestBar';
import { Setup } from './Setup';
import { SidePanel } from './SidePanel';
import { facts as factsOf } from './state';
import type { Store, View } from './store';
import { Teams } from './Teams';

const CONN = { live: 'live', lost: 'lost', static: 'stat', loading: 'loading' } as const;
const ARROWS: Record<string, number> = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 };

/** Width of the unit and height of its scrolling body: the container's, never the window's. */
function useSize(ready: boolean) {
  const root = useRef<HTMLElement>(null), body = useRef<HTMLDivElement>(null);
  const [size, setSize] = useState({ W: 1000, bodyH: 0 });
  useLayoutEffect(() => {
    const measure = () => {
      /* a unit that is not rendered has no size: it keeps the one it had */
      setSize(s => {
        const W = Math.round(root.current?.clientWidth || s.W), bodyH = body.current?.clientHeight || s.bodyH;
        return s.W === W && s.bodyH === bodyH ? s : { W, bodyH };
      });
    };
    measure();
    if (!ready || typeof ResizeObserver === 'undefined') return;
    const observer = new ResizeObserver(measure);
    observer.observe(root.current!);
    observer.observe(body.current!);
    return () => observer.disconnect();
  }, [ready]);
  return { root, body, ...size };
}

export function FactoryApp({ store }: { store: Store }) {
  const state = useSyncExternalStore(store.subscribe, store.get);
  const { snapshot, host, seq, shown } = state;
  const ready = snapshot.contract === CONTRACT;
  const t = useMemo(() => words(host.locale), [host.locale]);
  const facts = useMemo(() => (ready ? factsOf(snapshot) : null), [ready, snapshot, seq]);
  const { root, body, W, bodyH } = useSize(ready);
  const [panel, setPanel] = useState<Target | null>(null);
  const [said, setSaid] = useState({ text: '', n: 0 });
  const [rove, setRove] = useState('');
  const say = useCallback((text: string) => setSaid(s => ({ text, n: s.n + 1 })), []);
  const actions = useActions(store, t, say);
  const lastFocus = useRef<HTMLElement | null>(null), wasOpen = useRef(false);

  const can = new Set(host.can);
  const tabs: [View, string][] = [['floor', 'floor'], ['list', 'list'], ...(can.has('teams') ? [['teams', 'team'] as [View, string]] : []), ['setup', 'setup']];
  const view: View = tabs.some(x => x[0] === state.view) ? state.view : 'floor';
  const live = snapshot.connection === 'live';

  /* stage changes are announced, one line per update */
  const stageOf = useRef<Map<string, string> | null>(null);
  useEffect(() => {
    if (!ready) return;
    const before = stageOf.current;
    stageOf.current = new Map(snapshot.tickets.map(k => [k.id, k.stage]));
    const moved = before ? snapshot.tickets.filter(k => before.has(k.id) && before.get(k.id) !== k.stage) : [];
    if (moved.length > 1) say(t('movedN', { n: moved.length }));
    else if (moved.length) {
      const stage = snapshot.factory.stages.find(s => s.id === moved[0].stage);
      say(t('moved', { title: t.l(moved[0].title), stage: stage ? t.l(stage.label) : moved[0].stage }));
    }
  }, [seq]); // eslint-disable-line react-hooks/exhaustive-deps

  /* the host's tokens; the scene keeps its own colours */
  useLayoutEffect(() => {
    const el = root.current;
    const entries = Object.entries(host.tokens ?? {}).filter(([k]) => k.startsWith('--') && !k.startsWith('--fx-'));
    for (const [k, v] of entries) el?.style.setProperty(k, v);
    return () => { for (const [k] of entries) el?.style.removeProperty(k); };
  }, [host.tokens, ready, root]);

  const open = useCallback((target: Target, from?: HTMLElement | null) => {
    setPanel(current => {
      if (!current) lastFocus.current = from ?? (root.current?.ownerDocument.activeElement as HTMLElement | null);
      return target;
    });
  }, [root]);
  const close = useCallback(() => setPanel(null), []);

  useLayoutEffect(() => {
    if (panel) { wasOpen.current = true; return; }
    if (!wasOpen.current) return;
    wasOpen.current = false;
    const back = lastFocus.current;
    const to = back?.isConnected && back !== back.ownerDocument.body ? back : root.current?.querySelector<HTMLElement>('[data-rove][tabindex="0"]');
    to?.focus({ preventScroll: true });
  }, [panel, root]);

  if (!facts) {
    return <section ref={root} className="fx" data-theme={host.theme} lang={t.lang}><p className="fx-newer">{t('newer')}</p></section>;
  }

  const onKeyDown = (e: KeyboardEvent<HTMLElement>) => {
    const el = e.currentTarget, active = el.ownerDocument.activeElement as HTMLElement;
    if (panel) {
      if (e.key === 'Escape') { e.stopPropagation(); return close(); }
      if (e.key !== 'Tab') return;
      const stops = [...el.querySelectorAll<HTMLElement>('.fx-panel button:not(:disabled)')], i = stops.indexOf(active);
      if (e.shiftKey && i <= 0) { e.preventDefault(); stops.at(-1)?.focus(); }
      else if (!e.shiftKey && i === stops.length - 1) { e.preventDefault(); stops[0]?.focus(); }
      return;
    }
    const step = ARROWS[e.key];
    if (!step) return;
    /* the floor is one tab stop: arrows move between its rooms and doorways, and between tabs */
    for (const selector of ['[data-rove]', '[role=tab]']) {
      const stops = [...el.querySelectorAll<HTMLElement>(selector)], i = stops.indexOf(active);
      if (i < 0) continue;
      e.preventDefault();
      stops[(i + step + stops.length) % stops.length].focus();
    }
  };

  const fx: Fx = { store, t, snapshot, facts, now: store.now(), live, can: a => can.has(a), actions, open };
  const bad = snapshot.factory.check.problems.length;

  return (
    <FxContext.Provider value={fx}>
      <section ref={root} className={`fx${live && shown ? '' : ' is-frozen'}`} data-theme={host.theme} lang={t.lang} aria-label="2factory"
        style={(bodyH ? { '--bodyh': `${bodyH}px` } : {}) as CSSProperties} onKeyDown={onKeyDown}>
        <div className="fx-in" inert={!!panel}>
          <header className="fx-head">
            <div className="fx-tabs" role="tablist" aria-label="2factory">
              {tabs.map(([v, icon]) => (
                <button key={v} type="button" role="tab" data-tab={v} aria-selected={v === view} tabIndex={v === view ? 0 : -1} onClick={() => store.choose(v)}>
                  <Icon name={icon} />
                  <span>{t(v)}</span>
                  {v === 'setup' && bad > 0 && <b className="fx-pip" aria-label={bad === 1 ? t('bad1') : t('bad', { n: bad })}>{bad}</b>}
                </button>
              ))}
            </div>
            <div className={`fx-conn is-${snapshot.connection}`}><i /><span>{t(CONN[snapshot.connection])}</span></div>
          </header>
          {can.has('request') && (view === 'floor' || view === 'list') && <RequestBar />}
          <div className="fx-bars"><Bars view={view} /></div>
          <div ref={body} className="fx-body" role="tabpanel" aria-label={t(view)}>
            {view === 'floor' && <Floor width={W} height={bodyH} rove={rove} setRove={setRove} />}
            {view === 'list' && <ListView />}
            {view === 'teams' && <Teams />}
            {view === 'setup' && <Setup />}
          </div>
        </div>
        {panel && <div className="fx-scrim" onClick={close} />}
        {panel && <SidePanel key={JSON.stringify(panel)} target={panel} close={close} />}
        <div className="fx-say" role="status" aria-live="polite"><span key={said.n}>{said.text}</span></div>
      </section>
    </FxContext.Provider>
  );
}
