import { useEffect, useState } from 'react';
import { type Snapshot } from './lib/data';
import { useSnapshot } from './lib/useSnapshot';
import { FilterProvider } from './contexts/FilterContext';
import { ControlProvider, useControlPlane } from './contexts/ControlContext';
import { Layout } from './components/Layout';
import { ErrorBox } from './components/ErrorBox';
import { Factory, FactoryLoading } from './views/Factory';
import { TicketsList } from './views/TicketsList';
import { TicketDetail } from './views/TicketDetail';
import { PlanPage } from './views/Plan';
import { Numbers } from './views/Numbers';
import { Log } from './views/Log';
import { areaOf, redirect } from './lib/routes';

function useHashRoute(): string {
  // An address an older dashboard wrote is rewritten before anything matches it,
  // so a bookmark lands on the view that absorbed it and the nav highlights it.
  const read = () => {
    const to = redirect(window.location.hash);
    if (to !== window.location.hash) history.replaceState(null, '', to);
    return to;
  };
  const [hash, setHash] = useState<string>(read);
  useEffect(() => {
    const h = () => setHash(read());
    window.addEventListener('hashchange', h);
    return () => window.removeEventListener('hashchange', h);
  }, []);
  return hash;
}

/** Ages and "is it still alive" move by the clock, and an unchanged poll redraws nothing. */
function useEveryMinute() {
  const [, set] = useState(0);
  useEffect(() => {
    const timer = window.setInterval(() => set(n => n + 1), 60_000);
    return () => window.clearInterval(timer);
  }, []);
}

function matchTicketDetail(hash: string): string | null {
  const m = /^#\/tickets\/([^/?#]+)/.exec(hash);
  return m ? m[1] : null;
}

/** The one bar under the top bar: nothing can be changed. What is on screen is
 *  still real, frozen at the last good answer. The factory floor says so in its
 *  own bar, so not there. */
function StateBar({ error, retry }: { error: string | null; retry: () => void }) {
  const { mode } = useControlPlane();
  if (mode !== 'lost') return null;
  return (
    <div className="statebar is-lost" role="alert">
      <span>Lost connection to the dashboard server — showing the last data received. Changes are off. ({error})</span>
      <button type="button" onClick={retry}>Retry</button>
    </div>
  );
}

function AppInner({ snapshot, seenAt, hash, error, retry }: { snapshot: Snapshot; seenAt: number; hash: string; error: string | null; retry: () => void }) {
  useEveryMinute();
  const ticketId = matchTicketDetail(hash);
  const route = hash.split('?')[0]; // strip query for route matching
  const area = areaOf(hash);

  let view;
  if (area === 'factory') view = <Factory snapshot={snapshot} seenAt={seenAt} />;
  else if (route === '#/tickets') view = <TicketsList snapshot={snapshot} />;
  else if (ticketId) view = <TicketDetail snapshot={snapshot} ticketId={ticketId} />;
  else if (area === 'plan') view = <PlanPage snapshot={snapshot} />;
  else if (area === 'numbers') view = <Numbers snapshot={snapshot} />;
  else if (area === 'log') view = <Log snapshot={snapshot} />;
  else {
    const safeHash = hash.length > 80 ? hash.slice(0, 80) + '…' : hash;
    view = <ErrorBox title="Not found" body={`No route for ${safeHash}`} />;
  }

  return (
    <Layout
      snapshot={snapshot}
      seenAt={seenAt}
      active={hash}
      bar={area === 'factory' ? null : <StateBar error={error} retry={retry} />}
    >
      <div key={route} className="motion-safe:animate-fade-in">{view}</div>
    </Layout>
  );
}

export function App() {
  const hash = useHashRoute();
  const { snapshot, error, seenAt, refresh } = useSnapshot();

  // The first paint happens before any data exists. The views all index into
  // the snapshot at render, so they cannot run yet.
  if (!snapshot) {
    return (
      <Layout active={hash}>
        {error ? (
          <ErrorBox
            title="Cannot reach the dashboard server"
            body={`GET /api/snapshot failed: ${error}. The server that served this page is gone — restart it with \`bbs dashboard\`.`}
          />
        ) : areaOf(hash) === 'factory' ? <FactoryLoading /> : (
          <div className="p-6 text-sm" style={{ color: 'var(--text-secondary)' }}>Loading 2factory state…</div>
        )}
      </Layout>
    );
  }

  return (
    <FilterProvider projects={snapshot.projects}>
      <ControlProvider error={error} refresh={refresh}>
        <AppInner snapshot={snapshot} seenAt={seenAt} hash={hash} error={error} retry={refresh} />
      </ControlProvider>
    </FilterProvider>
  );
}
