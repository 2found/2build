/* Made-up tickets for a made-up clinic booking product, in contract v1 shape.
   Nothing here comes from a real ~/.babysit. Used by the tests and the second host. */
import { CONTRACT, type FactorySnapshot, type Kind, type Text } from './contract';

type Factory = FactorySnapshot['factory'];
type Ticket = FactorySnapshot['tickets'][number];
type Worker = FactorySnapshot['workers'][number];
type Need = FactorySnapshot['needs'][number];

export const SCENARIOS = ['busy', 'direct', 'crowd', 'stuck', 'empty', 'idle', 'lost', 'file', 'loading', 'custom', 'broken', 'all'] as const;
export type Scenario = (typeof SCENARIOS)[number];

const L = (en: string, vi: string) => ({ en, vi });

const role = (id: string, label: Text, edits: string[], never: Text, reviews = false) => ({ id, label, edits, reviews, never: [never] });
const ROLES: Factory['roles'] = [
  role('brief', L('Analyst', 'Người viết yêu cầu'), ['requirement.md'], L('Edits code', 'Sửa mã')),
  role('design', L('Designer', 'Người thiết kế'), ['design.md', 'prototype.html'], L('Edits code', 'Sửa mã')),
  role('plan', L('Planner', 'Người lập kế hoạch'), ['plan.md'], L('Edits code', 'Sửa mã')),
  role('build', L('Builder', 'Người làm'), ['**'], L('Reviews its own change', 'Tự soát việc của mình')),
  role('join', L('Integrator', 'Người ghép'), ['**'], L('Adds new scope', 'Thêm việc ngoài phạm vi')),
  role('review', L('Reviewer', 'Người soát'), ['**'], L('Skips a finding in silence', 'Bỏ qua lỗi mà không nói'), true),
  role('qa', L('Tester', 'Người kiểm thử'), ['**'], L('Passes without evidence', 'Cho qua khi chưa có bằng chứng'), true),
  role('release', L('Releaser', 'Người phát hành'), ['VERSION', 'CHANGELOG.md'], L('Ships without your go', 'Phát hành khi bạn chưa đồng ý')),
];

const stage = (id: string, label: Text, next: string[], roleId?: string, fail?: string) =>
  ({ id, label, next, ...(roleId ? { role: roleId } : {}), ...(fail ? { fail } : {}) });
const STAGES: Factory['stages'] = [
  stage('intake', L('Intake', 'Chờ làm'), ['brief', 'build']),
  stage('brief', L('Brief', 'Yêu cầu'), ['design', 'plan', 'build'], 'brief'),
  stage('design', L('Design', 'Thiết kế'), ['plan'], 'design'),
  stage('plan', L('Plan', 'Kế hoạch'), ['build'], 'plan'),
  stage('build', L('Build', 'Làm'), ['assemble', 'review'], 'build'),
  stage('assemble', L('Assemble', 'Ghép'), ['review'], 'join'),
  stage('review', L('Review', 'Soát'), ['qa', 'build'], 'review', 'build'),
  stage('qa', L('QA', 'Kiểm thử'), ['release', 'build'], 'qa', 'build'),
  stage('release', L('Release', 'Phát hành'), [], 'release'),
];
const GATES: Factory['gates'] = [
  { id: 'design-go', after: 'plan', label: L('Design approval', 'Duyệt thiết kế') },
  { id: 'release-go', after: 'qa', label: L('Release go', 'Đồng ý phát hành') },
];

const TITLES: [string, string][] = [
  ['Send a reminder the evening before a visit', 'Nhắc lịch vào tối hôm trước'], ['Let a patient move a visit without calling', 'Cho bệnh nhân tự dời lịch'], ['Show the next free slot on the first screen', 'Hiện giờ trống gần nhất ở màn hình đầu'], ['Print the day list for the front desk', 'In danh sách trong ngày cho lễ tân'], ['Stop two people booking the same slot', 'Không để hai người đặt cùng một giờ'], ['Import patients from a spreadsheet', 'Nhập bệnh nhân từ bảng tính'], ['Ask for a phone number only once', 'Chỉ hỏi số điện thoại một lần'], ['Late arrivals keep their place in line', 'Đến trễ vẫn giữ lượt'], ['Weekly report for each doctor', 'Báo cáo tuần cho từng bác sĩ'], ['Dark mode for the night desk', 'Giao diện tối cho ca đêm'], ['Search patients without accents', 'Tìm bệnh nhân không cần gõ dấu'], ['Close booking on public holidays', 'Khóa đặt lịch vào ngày lễ'], ['Undo a cancelled visit within an hour', 'Hoàn lại lịch vừa hủy trong một giờ'], ['Photo of the referral letter', 'Chụp giấy chuyển viện'],
];
const title = (i: number) => L(...TITLES[i % TITLES.length]);
const LONG = L('Move every stored appointment time to the clinic’s own time zone without changing one', 'Đổi giờ hẹn đã lưu sang múi giờ của phòng khám mà không làm lệch lịch nào');

/** A snapshot of one scenario, as read at `now`. */
export function fixture(name: Scenario = 'busy', now: number = Date.now()): FactorySnapshot {
  const ago = (minutes: number) => new Date(now - minutes * 60_000).toISOString();
  const secondsAgo = (s: number) => new Date(now - s * 1000).toISOString();

  const factory = (over: Partial<Factory> = {}): Factory => ({
    name: L('Lantern Clinic', 'Lantern Clinic'), source: null, roles: ROLES, stages: STAGES, gates: GATES, check: { at: ago(4), problems: [] }, ...over,
  });
  const ticket = (n: number, what: Text, at: string, state: Ticket['state'], minutes: number, over: Partial<Ticket> = {}): Ticket =>
    ({ id: `lc-${n}`, title: what, stage: at, state, since: ago(minutes), size: 'S', ...over });
  const worker = (id: string, n: number, at: string, kind: Kind | null, seconds: number, over: Partial<Worker> = {}): Worker =>
    ({ id, ticket: `lc-${n}`, stage: at, harness: 'Claude Code', model: 'sonnet', via: 'orca', activity: kind ? { kind, at: secondsAgo(seconds) } : null, ...over });
  const need = (id: string, kind: Need['kind'], n: number, what: Text, minutes: number | null, why: Text): Need =>
    ({ id, kind, ticket: `lc-${n}`, title: what, since: minutes === null ? null : ago(minutes), why });
  const backlog = (n: number) => Array.from({ length: n }, (_, i) => ticket(200 + i, title(i + 3), 'intake', 'waiting', 600 + i * 190, { size: ['S', 'M', 'XS', 'L'][i % 4] }));
  const shipped = (n: number) => Array.from({ length: n }, (_, i) => ticket(900 + i, title(i + 7), 'release', 'done', 700 + i * 660));

  const fig = (value: number | null, before: number | null, few = false) => ({ now: value, before, few });
  const upkeep = {
    on: true, schedule: L('Mondays 09:00', 'thứ Hai 9:00'), next: new Date(now + 7 * 864e5).toISOString(),
    last: L('slow login test, 41 s to 6 s', 'test đăng nhập chậm, từ 41 còn 6 giây'), running: false,
  };
  const base = (): FactorySnapshot => ({
    contract: CONTRACT, at: new Date(now).toISOString(), connection: 'live', factory: factory(),
    flow: { shipped: fig(14, 9), lead: fig(214, 340), repair: fig(.21, .33) }, upkeep: { ...upkeep },
    tickets: [], workers: [], needs: [], teams: [],
  });

  const busy = (): FactorySnapshot => ({
    ...base(),
    tickets: [
      ticket(118, title(0), 'plan', 'gate', 14, { size: 'M', team: 'fm-reminders' }),
      ticket(121, L('Phase 1: reminders you can answer', 'Chặng 1: nhắc lịch trả lời được'), 'qa', 'gate', 52, { size: 'L', pack: 3, team: 'fm-reminders' }),
      ticket(131, title(4), 'build', 'running', 38, { size: 'L', team: 'fm-reminders' }),
      ticket(132, title(1), 'build', 'running', 35, { size: 'M', team: 'fm-reminders' }),
      ticket(133, LONG, 'build', 'stuck', 96, { size: 'XL', team: 'fm-reminders' }),
      ticket(134, title(2), 'build', 'waiting', 12, { team: 'fm-reminders' }),
      ticket(141, title(6), 'review', 'running', 9),
      ticket(142, L('Phase 2: moving a visit', 'Chặng 2: dời lịch'), 'assemble', 'running', 6, { size: 'L', pack: 2, team: 'fm-reminders' }),
      ticket(143, title(10), 'design', 'running', 21, { size: 'M' }),
      ticket(144, title(11), 'brief', 'running', 3),
      ticket(145, title(7), 'qa', 'running', 17, { size: 'M' }),
      ticket(146, title(9), 'plan', 'paused', 1500),
      ...backlog(17), ...shipped(14),
    ],
    workers: [
      worker('cc-4f1a', 131, 'build', 'edit', 8), worker('cc-77b0', 132, 'build', 'test', 31),
      worker('cc-90de', 133, 'build', 'run', 2900, { stuck: { since: ago(44), why: L('It asked for a copy of the old schedule data that only you have.', 'Nó cần bản dữ liệu lịch cũ mà chỉ bạn có.') } }),
      worker('cc-1c52', 141, 'review', 'read', 5, { via: 'direct', model: 'opus' }), worker('cc-a8e3', 142, 'assemble', 'run', 19),
      worker('omp-31f', 143, 'design', 'browse', 12, { harness: 'OMP', model: null, via: 'direct' }),
      worker('cx-6620', 144, 'brief', 'think', 4, { harness: 'Codex', via: 'direct' }), worker('cc-e019', 145, 'qa', 'browse', 340, { model: 'opus' }),
    ],
    needs: [
      need('n1', 'gate', 121, L('Release phase 1: reminders', 'Phát hành chặng 1: nhắc lịch'), 52, L('Tested on the exact change that would ship. Nothing goes out before you say so.', 'Đã kiểm trên đúng bản sẽ phát hành. Bạn chưa đồng ý thì chưa có gì lên.')),
      need('n2', 'gate', 118, title(0), 14, L('The design and its prototype are ready. The worker waits for your answer.', 'Thiết kế và bản thử đã xong. Người làm đang chờ bạn trả lời.')),
      need('n3', 'stuck', 133, LONG, 44, L('It asked for a copy of the old schedule data that only you have.', 'Nó cần bản dữ liệu lịch cũ mà chỉ bạn có.')),
      need('n4', 'decide', 200, L('Offer video visits?', 'Có làm khám qua video không?'), null, L('Expected: 10 more visits a week.', 'Dự kiến: thêm 10 lượt khám một tuần.')),
      need('n5', 'check', 903, L('Fewer missed visits after reminders?', 'Có nhắc lịch thì bớt lỡ hẹn không?'), 1500, L('You planned to look two weeks after it shipped.', 'Bạn hẹn xem lại sau khi phát hành hai tuần.')),
      need('n6', 'mine', 201, L('Sign the text message contract', 'Ký hợp đồng gửi tin nhắn'), 4000, L('Assigned to you, nothing blocks it.', 'Giao cho bạn, không vướng gì.')),
    ],
    teams: [
      { id: 'fm-reminders', about: L('Reminders and moving a visit', 'Nhắc lịch và dời lịch'), state: 'live', tickets: 7 },
      { id: 'fm-billing', about: L('Invoices for insurers', 'Hóa đơn cho bảo hiểm'), state: 'gone', since: ago(130), tickets: 3 },
    ],
  });

  /* every clock of a page that stopped reading `minutes` ago */
  const frozen = (connection: 'lost' | 'static', minutes: number): FactorySnapshot => {
    const s = busy(), back = (x: string) => new Date(Date.parse(x) - minutes * 60_000).toISOString();
    return {
      ...s, connection, at: ago(minutes),
      tickets: s.tickets.map(k => ({ ...k, since: k.since && back(k.since) })),
      workers: s.workers.map(w => ({ ...w, activity: w.activity && { ...w.activity, at: back(w.activity.at) }, stuck: w.stuck && { ...w.stuck, since: w.stuck.since && back(w.stuck.since) } })),
      needs: s.needs.map(n => ({ ...n, since: n.since && back(n.since) })),
    };
  };

  const scenarios: Record<Scenario, () => FactorySnapshot> = {
    busy,
    direct: () => ({
      ...base(),
      tickets: [ticket(141, title(6), 'review', 'running', 9), ticket(131, title(4), 'build', 'running', 38, { size: 'M' }), ...backlog(5), ...shipped(3)],
      workers: [worker('cc-1c52', 141, 'review', 'read', 5, { via: 'direct', model: 'opus' }), worker('cx-6620', 131, 'build', 'edit', 11, { via: 'direct', harness: 'Codex' })],
      flow: { shipped: fig(3, 1), lead: fig(95, 160, true), repair: fig(.33, 0, true) },
      upkeep: { on: false, schedule: upkeep.schedule, next: null, last: null, running: false },
    }),
    crowd: () => {
      const kinds: Kind[] = ['edit', 'test', 'run', 'read', 'browse', 'think'];
      const load = { build: 9, review: 3, qa: 3, design: 2, plan: 1, assemble: 1, brief: 1 };
      const tickets: Ticket[] = [], workers: Worker[] = [];
      let i = 0;
      for (const [at, n] of Object.entries(load)) {
        for (let k = 0; k < n; k++, i++) {
          tickets.push(ticket(300 + i, i === 4 ? LONG : title(i), at, 'running', 5 + i * 7, { size: ['S', 'M', 'L', 'S'][i % 4], team: i % 3 ? 'fm-reminders' : undefined }));
          workers.push(worker(`cc-${(4096 + i * 977).toString(16)}`, 300 + i, at, kinds[i % 6], 3 + i * 5));
        }
      }
      ['build', 'build', 'build', 'build', 'build', 'build', 'review', 'review', 'qa', 'qa', 'qa', 'plan']
        .forEach((at, k) => tickets.push(ticket(340 + k, title(k + 2), at, 'waiting', 20 + k * 9, { size: ['S', 'M'][k % 2] })));
      (['plan', 'plan', 'qa', 'qa', 'qa'] as const)
        .forEach((at, k) => tickets.push(ticket(360 + k, title(k + 5), at, 'gate', 10 + k * 33, { size: 'M' })));
      return {
        ...base(),
        tickets: [...tickets, ...backlog(44), ...shipped(19)],
        workers,
        needs: [4, 3, 2, 1, 0].map((n, k) => need(`g${n}`, 'gate', 360 + n, title(9 - k), 142 - k * 33, L('Ready and waiting for your answer.', 'Đã xong, đang chờ bạn trả lời.'))),
        teams: busy().teams,
        flow: { shipped: fig(19, 22), lead: fig(388, 301), repair: fig(.26, .18) },
      };
    },
    stuck: () => {
      const s = busy();
      return { ...s, workers: s.workers.map(w => (['cc-77b0', 'omp-31f', 'cc-1c52'].includes(w.id) ? { ...w, activity: null } : w)) };
    },
    empty: () => ({
      ...base(), flow: { shipped: fig(0, 0), lead: fig(null, null, true), repair: fig(null, null, true) },
      upkeep: { on: false, schedule: upkeep.schedule, last: null, running: false },
    }),
    idle: () => ({ ...base(), tickets: [...backlog(9), ticket(146, title(9), 'build', 'paused', 1500), ...shipped(14)] }),
    lost: () => frozen('lost', 6),
    file: () => frozen('static', 95),
    loading: () => ({ ...scenarios.empty(), connection: 'loading' }),
    /* several projects at once: each thing names its own, one session asks, one ticket is queued */
    all: () => {
      const s = busy(), group = 'clinic';
      return {
        ...s,
        tickets: [...s.tickets.map(k => ({ ...k, group })), { ...ticket(160, title(8), 'design', 'waiting', 4), group: 'shop', queued: L('2 agents are already at work', 'đang có 2 phiên làm') }],
        workers: [
          ...s.workers.map(w => ({ ...w, group, reachable: w.via === 'orca', ...(w.id === 'cc-4f1a' ? { title: 'Reminder replies' } : {}) })),
          { ...worker('cc-b00c', 0, 'build', 'idle', 90), ticket: null, stage: null, group: 'shop', reachable: true },
        ],
        needs: [
          ...s.needs.slice(0, 2).map(n => ({ ...n, group })),
          { ...need('n-take', 'take', 121, title(4), 25, L('Finished and checked.', 'Đã xong và đã kiểm.')), group },
          { id: 'n-ask', kind: 'ask', worker: 'cc-b00c', group: 'shop', title: 'shop · Claude Code', since: ago(2) },
          ...s.needs.slice(2).map(n => ({ ...n, group })),
          { ...need('n-old', 'stuck', 134, title(2), 30 * 24 * 60, L('No report for a month.', 'Một tháng không báo gì.')), group },
        ],
      };
    },
    custom: () => {
      const s = busy(), stages = [...STAGES];
      stages.splice(8, 0, stage('privacy', L('Privacy check', 'Kiểm riêng tư'), ['release', 'build'], 'privacy', 'build'));
      return {
        ...s,
        factory: factory({
          source: '.babysit/factory/', stages, gates: [GATES[0], { ...GATES[1], after: 'privacy' }],
          roles: [...ROLES, role('privacy', L('Privacy reviewer', 'Người soát riêng tư'), [], L('Edits code', 'Sửa mã'), true)],
        }),
        tickets: [
          ...s.tickets.map(k => (k.id === 'lc-121' ? { ...k, stage: 'privacy' } : k)),
          ticket(150, title(5), 'privacy', 'running', 4, { size: 'M' }), ticket(151, title(13), 'spike', 'waiting', 2000),
        ],
        workers: [...s.workers, worker('cc-3d77', 150, 'privacy', 'read', 6)],
      };
    },
    broken: () => ({
      ...busy(),
      factory: factory({
        source: '.babysit/factory/', fallback: 'last',
        check: {
          at: ago(2),
          problems: [
            { code: 'unreachable', file: 'workflows/default.yaml', line: 41, stage: 'privacy', text: 'Nothing leads to this stage.' },
            { code: 'unreviewed_edit', file: 'workflows/default.yaml', line: 18, stage: 'build', text: 'A path from here ships an edit that only its author has seen.' },
            { code: 'unknown_field', file: 'roles/tester.yaml', line: 4, stage: 'qa', text: 'Unknown field “reviewz”.' },
          ],
        },
      }),
    }),
  };
  return scenarios[name]();
}

/** One real change: a running ticket passes to its next stage. */
export function step(s: FactorySnapshot, now: number = Date.now()): FactorySnapshot {
  const next = structuredClone(s), ids = next.factory.stages.map(x => x.id);
  next.at = new Date(now).toISOString();
  next.workers.forEach((w, i) => { if (w.activity && !w.stuck) w.activity.at = new Date(now - (i % 5) * 6000).toISOString(); });
  const movable = next.workers.filter(w => !w.stuck && w.stage !== 'release' && next.tickets.find(k => k.id === w.ticket)?.state === 'running');
  const w = movable.find(x => x.stage === 'build' || x.stage === 'plan') ?? movable[0];
  if (!w) return next;
  const moved = next.tickets.find(k => k.id === w.ticket)!;
  moved.stage = w.stage = ids[ids.indexOf(moved.stage) + 1];
  moved.since = next.at;
  delete w.role;
  return next;
}
