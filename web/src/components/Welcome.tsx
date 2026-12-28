// The way in for a person: what this machine still needs, and the first
// project. Shown instead of the floor while there is no project, and as a
// dialog when another is added.

import { useCallback, useEffect, useState, type ReactNode } from 'react';
import { Check } from 'lucide-react';
import { addProject, fetchSetup, openOrca, pickFolder, setupProject, type Setup, type SetupProject } from '../lib/api';
import { useLocale } from '../lib/locale';
import { Button } from './Button';
import { Field, inputStyle } from './Field';
import { Modal } from './Modal';

const WORDS = {
  en: {
    title: 'Open the factory', lead: 'Three things, once. After that you only say what you want built.',
    orca: 'Orca', orcaWhy: 'The app where your agents work. You can watch them and talk to them there.',
    orcaGet: 'Get Orca', orcaOpen: 'Open Orca', orcaOk: 'Open and answering',
    agent: 'An agent', agentWhy: 'It does the work, on your own subscription, and runs commands without asking about each one.', agentOk: '{n} is ready', agentRun: 'Run this in a terminal, then check again:',
    project: 'A project', projectWhy: 'A folder on this computer. Choose an empty one for a new idea.',
    again: 'Check again', choose: 'Choose a folder', add: 'Add', added: 'Added', from: 'Already in Orca', path: 'Or type its full path', use: 'Use this folder',
    noGit: '{d} has no history yet. The factory keeps one with git.', make: 'Set it up',
    learnT: '{n} is in', learn: 'An agent can now learn how to run and check it. That takes a few minutes and makes later work better. You can also do it later.',
    learnGo: 'Let an agent learn it', later: 'Later', learning: 'An agent is on it, in Orca.', done: 'Go to the floor', dialog: 'Add a project', working: 'One moment…',
  },
  vi: {
    title: 'Mở nhà máy', lead: 'Ba việc, làm một lần. Sau đó bạn chỉ cần nói muốn làm gì.',
    orca: 'Orca', orcaWhy: 'Ứng dụng nơi agent làm việc. Bạn xem và nói chuyện với chúng ở đó.',
    orcaGet: 'Tải Orca', orcaOpen: 'Mở Orca', orcaOk: 'Đang mở, có trả lời',
    agent: 'Một agent', agentWhy: 'Nó làm việc bằng gói thuê bao của chính bạn, và tự chạy lệnh mà không hỏi từng lệnh.', agentOk: '{n} đã sẵn sàng', agentRun: 'Chạy lệnh này trong terminal rồi kiểm lại:',
    project: 'Một dự án', projectWhy: 'Một thư mục trên máy này. Ý tưởng mới thì chọn thư mục trống.',
    again: 'Kiểm lại', choose: 'Chọn thư mục', add: 'Thêm', added: 'Đã thêm', from: 'Đang có trong Orca', path: 'Hoặc gõ đường dẫn đầy đủ', use: 'Dùng thư mục này',
    noGit: '{d} chưa có lịch sử. Nhà máy giữ lịch sử bằng git.', make: 'Tạo giúp tôi',
    learnT: 'Đã thêm {n}', learn: 'Giờ agent có thể tìm hiểu cách chạy và kiểm thử dự án. Mất vài phút, về sau làm việc tốt hơn. Để sau cũng được.',
    learnGo: 'Cho agent tìm hiểu', later: 'Để sau', learning: 'Agent đang tìm hiểu, trong Orca.', done: 'Vào xưởng', dialog: 'Thêm dự án', working: 'Chờ một chút…',
  },
};
type Words = typeof WORDS.en;
const fill = (s: string, values: Record<string, string>) => s.replace(/\{(\w)\}/g, (_, k) => values[k] ?? '');
const messageOf = (e: unknown) => (e instanceof Error ? e.message : String(e));

function useSetup() {
  const [setup, setSetup] = useState<Setup | null>(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const act = useCallback(async <T,>(work: () => Promise<T>): Promise<T | undefined> => {
    setBusy(true);
    setError('');
    try {
      return await work();
    } catch (e) {
      setError(messageOf(e));
    } finally {
      setBusy(false);
    }
  }, []);
  const load = useCallback(() => act(async () => setSetup(await fetchSetup())), [act]);
  /* one act, so that a refusal stays on the page */
  const wakeOrca = () => act(async () => { await openOrca(); setSetup(await fetchSetup()); });
  useEffect(() => { void load(); }, [load]);
  return { setup, error, busy, act, load, wakeOrca };
}
type SetupState = ReturnType<typeof useSetup>;

function Step({ n, done, title, why, children }: { n: number; done: boolean; title: string; why: string; children?: ReactNode }) {
  return (
    <li className="grid grid-cols-[28px_minmax(0,1fr)] gap-3 px-4 py-4" style={{ borderTop: n > 1 ? '1px solid var(--border-hairline)' : 0 }}>
      <span className="grid h-7 w-7 place-items-center rounded-full border" aria-hidden="true"
        style={{ borderColor: done ? 'var(--ok-text)' : 'var(--border-emphasis)', color: done ? 'var(--ok-text)' : 'var(--text-secondary)', fontSize: 13 }}>
        {done ? <Check size={14} strokeWidth={2} /> : n}
      </span>
      <div className="min-w-0 space-y-2">
        <h2 style={{ fontSize: 14, fontWeight: 600 }}>{title}</h2>
        <p style={{ fontSize: 13, color: 'var(--text-secondary)' }}>{why}</p>
        {children}
      </div>
    </li>
  );
}

/** Choosing a folder, or one Orca already has; ends with the offer to learn it. */
function AddProject({ w, state, onDone, main }: { w: Words; state: SetupState; onDone: (slug: string) => void; main: boolean }) {
  const { setup, busy, act, error } = state;
  const [path, setPath] = useState('');
  const [bare, setBare] = useState('');
  const [added, setAdded] = useState<{ slug: string; name: string } | null>(null);
  const [learning, setLearning] = useState(false);

  const add = (dir: string, create = false) => act(async () => {
    const result = await addProject(dir, create);
    if (result.bare) return setBare(dir);
    setBare('');
    if (result.ready) onDone(result.project);
    else setAdded({ slug: result.project, name: result.dir.split('/').pop() || result.project });
  });
  const choose = () => act(async () => {
    const { dir } = await pickFolder();
    if (dir) await add(dir);
  });

  if (added) {
    return (
      <div className="space-y-3">
        <p style={{ fontSize: 14, fontWeight: 600 }}>{fill(w.learnT, { n: added.name })}</p>
        <p style={{ fontSize: 13, color: 'var(--text-secondary)' }} role="status">{learning ? w.learning : w.learn}</p>
        <div className="flex flex-wrap gap-2">
          {learning ? <Button variant="primary" size="lg" onClick={() => onDone(added.slug)}>{w.done}</Button> : <>
            <Button variant="primary" size="lg" disabled={busy} onClick={() => void act(async () => { await setupProject(added.slug); setLearning(true); })}>{w.learnGo}</Button>
            <Button size="lg" onClick={() => onDone(added.slug)}>{w.later}</Button>
          </>}
        </div>
        <Refusal text={error} />
      </div>
    );
  }
  const known: SetupProject[] = (setup?.projects ?? []).filter(p => !p.slug);
  return (
    <div className="space-y-3">
      {setup?.pick_folder && <Button variant={main ? 'primary' : 'secondary'} size="lg" disabled={busy} onClick={() => void choose()}>{w.choose}</Button>}
      {bare && (
        <div className="space-y-2 px-3 py-3" style={{ backgroundColor: 'var(--signal-you-wash)', color: 'var(--signal-you-text)', borderRadius: 'var(--radius-md)', fontSize: 13 }}>
          <p>{fill(w.noGit, { d: bare.split('/').pop() || bare })}</p>
          <Button disabled={busy} onClick={() => void add(bare, true)}>{w.make}</Button>
        </div>
      )}
      <form onSubmit={e => { e.preventDefault(); void add(path.trim()); }}>
        <Field label={w.path}>
          {id => (
            <span className="flex gap-2">
              <input id={id} value={path} onChange={e => setPath(e.target.value)} spellCheck={false} style={{ ...inputStyle, fontFamily: 'var(--mono)' }} />
              <Button type="submit" size="lg" disabled={busy || !path.trim()}>{w.use}</Button>
            </span>
          )}
        </Field>
      </form>
      {known.length > 0 && (
        <div>
          <h3 style={{ fontSize: 13, fontWeight: 500, color: 'var(--text-secondary)', marginBottom: 4 }}>{w.from}</h3>
          <ul className="overflow-y-auto" style={{ maxHeight: 260, border: '1px solid var(--border-hairline)', borderRadius: 'var(--radius-md)' }}>
            {known.map((p, i) => (
              <li key={p.dir} className="flex items-center gap-3 px-3 py-2" style={{ borderTop: i ? '1px solid var(--border-hairline)' : 0 }}>
                <span className="min-w-0 flex-1">
                  <span className="block truncate" style={{ fontSize: 13, fontWeight: 500 }}>{p.name}</span>
                  <span className="block truncate font-mono" style={{ fontSize: 12, color: 'var(--text-secondary)' }}>{p.dir}</span>
                </span>
                <Button disabled={busy} aria-label={`${w.add} ${p.name}`} onClick={() => void add(p.dir)}>{w.add}</Button>
              </li>
            ))}
          </ul>
        </div>
      )}
      <Refusal text={error} />
    </div>
  );
}

function Refusal({ text }: { text: string }) {
  return text ? <p role="alert" style={{ fontSize: 13, fontWeight: 500, color: 'var(--signal-stuck-text)' }}>{text}</p> : null;
}

/** `open`: there is a floor to go to already. */
export function Welcome({ open = false, onDone }: { open?: boolean; onDone: (slug: string) => void }) {
  const w = WORDS[useLocale()];
  const state = useSetup();
  const { setup, busy, load, wakeOrca, error } = state;
  const orca = setup?.orca === 'ready', agent = setup?.agent.state === 'ready';
  return (
    <section className="mx-auto w-full max-w-[640px] px-4 py-8" aria-label={w.title}>
      <h1 style={{ fontFamily: 'var(--signage)', fontSize: 22, fontWeight: 700 }}>{w.title}</h1>
      <p style={{ color: 'var(--text-secondary)', margin: '4px 0 16px' }}>{w.lead}</p>
      {open && <p style={{ marginBottom: 16 }}><Button onClick={() => onDone('')}>{w.done}</Button></p>}
      {!setup ? <p role="status">{error || w.working}</p> : (
        <ol style={{ backgroundColor: 'var(--surface-card)', border: '1px solid var(--border-hairline)', borderRadius: 'var(--radius-md)' }}>
          <Step n={1} done={orca} title={w.orca} why={orca ? w.orcaOk : w.orcaWhy}>
            {setup.orca === 'missing' && (
              <div className="flex flex-wrap items-center gap-2">
                <a href="https://onorca.dev" target="_blank" rel="noreferrer" style={{ fontWeight: 600, color: 'var(--accent)' }}>{w.orcaGet}</a>
                <Button disabled={busy} onClick={() => void load()}>{w.again}</Button>
              </div>
            )}
            {setup.orca === 'closed' && <Button variant="primary" size="lg" disabled={busy} onClick={() => void wakeOrca()}>{w.orcaOpen}</Button>}
          </Step>
          <Step n={2} done={agent} title={w.agent} why={agent ? fill(w.agentOk, { n: setup.agent.name }) : w.agentWhy}>
            {!agent && (
              <div className="space-y-2" style={{ fontSize: 13 }}>
                {setup.agent.state === 'plugin' ? <>
                  <p>{w.agentRun}</p>
                  <code className="block overflow-x-auto px-3 py-2 font-mono" style={{ fontSize: 12, backgroundColor: 'var(--surface-2)', borderRadius: 'var(--radius-md)' }}>{setup.agent.fix}</code>
                </> : <p style={{ overflowWrap: 'anywhere' }}>{setup.agent.fix}</p>}
                <Button disabled={busy} onClick={() => void load()}>{w.again}</Button>
              </div>
            )}
          </Step>
          <Step n={3} done={false} title={w.project} why={w.projectWhy}>
            <AddProject w={w} state={state} onDone={onDone} main={orca && agent} />
          </Step>
        </ol>
      )}
    </section>
  );
}

export function AddProjectModal({ open, onClose, onDone }: { open: boolean; onClose: () => void; onDone: (slug: string) => void }) {
  const w = WORDS[useLocale()];
  return (
    <Modal open={open} onClose={onClose} title={w.dialog} width={560}>
      {open && <AddInside w={w} onDone={onDone} />}
    </Modal>
  );
}
function AddInside({ w, onDone }: { w: Words; onDone: (slug: string) => void }) {
  const state = useSetup();
  return state.setup ? <AddProject w={w} state={state} onDone={onDone} main /> : <p role="status">{state.error || w.working}</p>;
}
