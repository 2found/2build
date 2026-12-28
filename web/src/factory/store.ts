/* What the host told the unit, held outside React so `update` changes only what differs. */
import { CONTRACT, type FactorySnapshot, type Host } from './contract';
import { nowAt, signature } from './state';

export type View = NonNullable<Host['view']>;

export interface State {
  host: Host;
  snapshot: FactorySnapshot;
  view: View;
  /** counts snapshots, so a redraw for any other reason is not taken for new facts */
  seq: number;
  received: number;
  /** false while nobody can see the unit */
  shown: boolean;
}

export class Store {
  private state: State;
  private clock = Date.now();
  private states = '';
  private readonly subs = new Set<() => void>();
  private readonly ticks = new Set<() => void>();
  private timer: ReturnType<typeof setInterval> | undefined;

  constructor(host: Host) {
    this.state = { host, snapshot: host.snapshot, view: host.view ?? 'floor', seq: 0, received: this.clock, shown: true };
    this.states = this.workerStates();
    this.wake();
  }

  get = () => this.state;
  subscribe = (fn: () => void) => { this.subs.add(fn); return () => { this.subs.delete(fn); }; };
  onTick = (fn: () => void) => { this.ticks.add(fn); return () => { this.ticks.delete(fn); }; };
  now = () => nowAt(this.state.snapshot, this.state.received, this.clock);

  update(snapshot: FactorySnapshot) {
    this.clock = Date.now();
    this.commit({ snapshot, seq: this.state.seq + 1, received: this.clock });
  }

  set({ view, ...rest }: Partial<Omit<Host, 'snapshot'>>) {
    this.commit({ host: { ...this.state.host, ...rest }, ...(view ? { view } : {}) });
  }

  /** a tab the person chose; the host is told */
  choose(view: View) {
    this.commit({ view });
    this.state.host.onView?.(view);
  }

  /** unseen, the unit keeps no timer and moves nothing; seen again, it reads the clock at once */
  show(shown: boolean) {
    if (shown === this.state.shown) return;
    clearInterval(this.timer);
    if (shown) {
      this.clock = Date.now();
      this.wake();
    }
    this.commit({ shown });
  }

  stop() {
    clearInterval(this.timer);
    this.subs.clear();
    this.ticks.clear();
  }

  private wake() {
    this.timer = setInterval(() => this.tick(), 1000);
  }

  private commit(next: Partial<State>) {
    this.state = { ...this.state, ...next };
    this.states = this.workerStates();
    this.subs.forEach(fn => fn());
  }

  private workerStates() {
    return this.state.snapshot.contract === CONTRACT ? signature(this.state.snapshot, this.now()) : '';
  }

  /* ages move once a second; the floor is redrawn only when a worker changes state */
  private tick() {
    if (this.state.snapshot.connection !== 'live' || document.hidden) return;
    this.clock = Date.now();
    this.ticks.forEach(fn => fn());
    if (this.workerStates() !== this.states) this.commit({});
  }
}
