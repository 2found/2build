/* `mount(el, host)` outside, React inside. */
import { createRoot } from 'react-dom/client';
import type { FactorySnapshot, Host } from './contract';
import { FactoryApp } from './FactoryApp';
import { Store } from './store';
import './factory.css';
import './scene.css';
import './sprites/sprites.css';

export interface Handle {
  update(s: FactorySnapshot): void;
  set(p: Partial<Omit<Host, 'snapshot'>>): void;
  destroy(): void;
}

export function mount(el: HTMLElement, host: Host): Handle {
  const box = el.ownerDocument.createElement('div');
  box.className = 'fx-host';
  el.replaceChildren(box);
  const store = new Store(host), root = createRoot(box);
  root.render(<FactoryApp store={store} />);
  /* scrolled away, or hidden by its host: rest until seen again */
  const watch = typeof IntersectionObserver === 'undefined' ? null : new IntersectionObserver(seen => store.show(seen.at(-1)!.isIntersecting));
  watch?.observe(box);
  let gone = false;
  return {
    update: s => { if (!gone) store.update(s); },
    set: p => { if (!gone) store.set(p); },
    destroy() {
      if (gone) return;
      gone = true;
      watch?.disconnect();
      store.stop();
      box.remove();
      /* a host may call this while its own React is rendering, where a root cannot unmount */
      queueMicrotask(() => root.unmount());
    },
  };
}
