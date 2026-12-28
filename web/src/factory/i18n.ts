/* The unit ships English and Vietnamese and follows its host. */
import type { Text } from './contract';

const en = {
  needs: 'Needs you', see: 'See', none: 'Nothing needs you', noneSub: 'The factory asks here when it does.', working: 'On shift', all: 'Show all {n}', fewer: 'Show fewer',
  floor: 'Floor', list: 'List', teams: 'Teams', setup: 'Setup', live: 'Live', lost: 'Connection lost', stat: 'Snapshot', loading: 'Opening the factory',
  lostBar: 'Lost connection. This is the floor as of {t}.', retry: 'Retry', staticBar: 'Read-only snapshot from {t}.',
  hasBad: 'The factory files have {n} problems.', hasBad1: 'The factory files have 1 problem.', showsLast: 'The floor shows the last version that passed.', showsBuiltin: 'The floor shows the built-in default.', seeSetup: 'See problems',
  stray: '{n} tickets stand on a stage that no longer exists', stray1: '1 ticket stands on a stage that no longer exists',
  ask: 'What should be built?', askEg: 'Say it in your own words: a feature, a fix, a question about the product', askWhere: 'In', askPick: 'Choose a project', askNext: 'Next on the list:', addPlace: 'Add a project…', askHow: 'When to ask you', askFirst: 'Ask me first', askAuto: 'Just build it',
  askFirstWhat: 'You see the plan before anything is built.', askAutoWhat: 'You see it when it is finished.', askShelf: 'Keep for later', askGo: 'Start', askBusy: 'Starting…', askStarted: 'An agent has it.', askQueued: 'In line. It starts by itself:', askStuck: 'Saved, but no agent took it:', askKept: 'Kept for later.', start: 'Start', startNow: 'Start anyway', take: 'Commit', takeRelease: 'Commit and release',
  k_take: 'Finished, for you to try', b_take: 'Try it', takeIt: 'Take it…', takeSure: 'Tried it and happy? An agent commits it. A release also puts it in front of your users.', back: 'Back',
  k_gate: 'Waiting for your go', k_ask: 'An agent is asking you', b_ask: 'Answer', showOrca: 'Show in Orca', queued: 'Queued', older: '{n} older', hideOlder: 'Hide older', k_stuck: 'Stuck', k_decide: 'Go, later or drop', k_check: 'Result due', k_mine: 'Yours, ready', b_gate: 'Review', b_stuck: 'See why', b_decide: 'Decide', b_check: 'Record', b_mine: 'Open',
  a_edit: 'Editing', a_run: 'Running a command', a_test: 'Testing', a_read: 'Reading', a_browse: 'In the browser', a_think: 'Thinking', a_none: 'Activity unknown', a_quiet: 'Quiet', a_stuck: 'Stuck',
  s_edit: 'Editing', s_run: 'Running', s_test: 'Testing', s_read: 'Reading', s_browse: 'Browsing', s_think: 'Thinking', s_none: 'Unknown', s_quiet: 'Quiet', s_stuck: 'Stuck',
  ago: '{t} ago', u_s: '{n}s', u_m: '{n}m', u_h: '{n}h', u_d: '{n}d', gate: 'Your go', gateEmpty: 'Gate, nobody waiting', here: '{n} here', stuckN: '{n} stuck', workers: '{n} on shift', waiting: '{n} waiting', shipped7: '{n} shipped in 7 days',
  st_waiting: 'Waiting', st_running: 'In work', st_stuck: 'Stuck', st_gate: 'Needs your go', st_paused: 'Paused', st_done: 'Shipped', ticket: 'Ticket', state: 'State', worker: 'Worker', activity: 'Activity', updated: 'Changed',
  open: 'Open ticket', pause: 'Pause', resume: 'Resume', cancel: 'Cancel ticket', keep: 'Keep it', sure: 'A session at work is not stopped. You can restore the ticket later.', close: 'Close', session: 'Session', runs: 'Runs in', orca: 'Orca worktree', directRun: 'Its own terminal, no team', team: 'Team', size: 'Size', path: 'Way through', lastSeen: 'Last activity', noSession: 'No session attached', unknownWhy: 'This session does not report what it does. It counts as neither working nor stuck.', noTicket: 'Session without a ticket', noTickets: 'Sessions without a ticket',
  flow: '7 days, against the 7 before', shipped: 'Shipped', lead2: 'Start to landed', repair: 'Repairs', doneN: '{n} shipped', was: 'was {v}', few: 'Too few to judge',
  upkeep: 'Upkeep', upOn: 'Weekly, {d}', upOff: 'Off', upNext: 'Next {d}', upLast: 'Last fix: {d}', upNever: 'Has not run yet', turnOn: 'Turn on', turnOff: 'Turn off', runNow: 'Run once', upRunning: 'Looking for one costly thing', upWhat: 'Once a week it finds one costly thing, fixes it and has it reviewed.', upWarn: '{d}: the agent works alone, without asking. Its fix waits for you, uncommitted.',
  blueprint: 'Setup', bpSum: '{s} stages, {g} gates', ok: 'Check passed', bad: '{n} problems', bad1: '1 problem', builtin: 'Built-in default', roles: 'Roles', role: 'Role', edits: 'Edits', reviews: 'Reviews', never: 'Never', line: 'The line', by: 'by {r}', person: 'You', checkAt: 'bbs factory check, {t}', noProblems: 'Every stage can be reached and left, and every edit is reviewed by someone else.', yes: 'Yes',
  emptyT: 'The factory is ready', emptyB: 'The lights come on with the first ticket.', create: 'New ticket', idle: 'All quiet', idleSub: 'Lights come on when a session starts.', roomEmpty: 'No ticket here', upTo: 'Showing {a} of {b}', showRows: 'Show all {n}',
  leadLive: 'Lead live', leadGone: 'Lead gone since {t}', leadGoneNow: 'Lead gone', leadHeld: 'On hold', tickets: '{n} tickets', tickets1: '1 ticket', startTeam: 'Start team', retire: 'Retire', noTeams: 'No team', noTeamsB: 'Direct sessions need none. Start one to hand over a whole project.',
  sent: 'Sent', failed: 'That did not work', branchTo: 'back to {s} when it fails', oldStage: 'Was on “{s}”', newer: 'This factory needs a newer view', moved: '{title} moved to {stage}', movedN: '{n} tickets changed stage',
  p_unknown_field: 'A field here is not one the factory knows.', p_bad_yaml: 'The file is not valid YAML.', p_missing_stage: 'It points at a stage that does not exist.', p_missing_role: 'It names a role that does not exist.', p_unreachable: 'Nothing leads to this stage.', p_no_way_out: 'There is no way from this stage to the end.', p_unreviewed_edit: 'A path from here ships an edit that only its author has seen.', p_duplicate_step: 'Two stages claim the same step.', p_missing_default: 'The default workflow is missing.',
};

export type Key = keyof typeof en;

const vi: Record<Key, string> = {
  needs: 'Cần bạn', see: 'Xem', none: 'Không có gì cần bạn', noneSub: 'Khi cần, nhà máy hỏi ở đây.', working: 'Trong ca', all: 'Xem cả {n}', fewer: 'Thu gọn',
  floor: 'Xưởng', list: 'Danh sách', teams: 'Đội', setup: 'Dây chuyền', live: 'Trực tiếp', lost: 'Mất kết nối', stat: 'Bản chụp', loading: 'Đang mở xưởng',
  lostBar: 'Mất kết nối. Đây là xưởng lúc {t}.', retry: 'Thử lại', staticBar: 'Bản chụp lúc {t}, chỉ để xem.',
  hasBad: 'Tệp dây chuyền có {n} lỗi.', hasBad1: 'Tệp dây chuyền có 1 lỗi.', showsLast: 'Xưởng đang theo bản đúng gần nhất.', showsBuiltin: 'Xưởng đang theo bản mặc định có sẵn.', seeSetup: 'Xem lỗi',
  stray: '{n} việc đang ở chặng không còn nữa', stray1: '1 việc đang ở chặng không còn nữa',
  ask: 'Bạn muốn làm gì?', askEg: 'Cứ viết theo lời bạn: một tính năng, một lỗi cần sửa, một điều muốn biết', askWhere: 'Dự án', askPick: 'Chọn dự án', askNext: 'Việc tiếp theo trong danh sách:', addPlace: 'Thêm dự án…', askHow: 'Khi nào thì hỏi bạn', askFirst: 'Hỏi tôi trước', askAuto: 'Làm luôn',
  askFirstWhat: 'Bạn xem kế hoạch rồi mới bắt đầu làm.', askAutoWhat: 'Làm xong bạn mới xem.', askShelf: 'Để sau', askGo: 'Bắt đầu', askBusy: 'Đang mở…', askStarted: 'Đã có agent nhận.', askQueued: 'Đang xếp hàng, tới lượt sẽ tự chạy:', askStuck: 'Đã lưu, nhưng chưa có agent nhận:', askKept: 'Đã cất, để sau làm.', start: 'Bắt đầu', startNow: 'Chạy luôn', take: 'Commit', takeRelease: 'Commit và phát hành',
  k_take: 'Xong, chờ bạn thử', b_take: 'Xem', takeIt: 'Nhận việc…', takeSure: 'Thử rồi và ưng? Agent sẽ commit. Phát hành là đưa luôn tới người dùng.', back: 'Quay lại',
  k_gate: 'Chờ bạn duyệt', k_ask: 'Phiên đang hỏi bạn', b_ask: 'Trả lời', showOrca: 'Mở trong Orca', queued: 'Đang xếp hàng', older: '{n} việc cũ hơn', hideOlder: 'Ẩn việc cũ', k_stuck: 'Bị kẹt', k_decide: 'Làm, để sau hay bỏ', k_check: 'Đến hạn ghi kết quả', k_mine: 'Việc của bạn', b_gate: 'Xem duyệt', b_stuck: 'Xem lý do', b_decide: 'Quyết định', b_check: 'Ghi kết quả', b_mine: 'Mở',
  a_edit: 'Đang sửa tệp', a_run: 'Đang chạy lệnh', a_test: 'Đang chạy test', a_read: 'Đang đọc', a_browse: 'Đang dùng trình duyệt', a_think: 'Đang nghĩ', a_none: 'Không rõ đang làm gì', a_quiet: 'Im lặng', a_stuck: 'Bị kẹt',
  s_edit: 'Sửa', s_run: 'Chạy lệnh', s_test: 'Test', s_read: 'Đọc', s_browse: 'Duyệt web', s_think: 'Nghĩ', s_none: 'Không rõ', s_quiet: 'Im lặng', s_stuck: 'Kẹt',
  ago: '{t} trước', u_s: '{n} giây', u_m: '{n} phút', u_h: '{n} giờ', u_d: '{n} ngày', gate: 'Chờ bạn', gateEmpty: 'Cổng, không ai chờ', here: '{n} việc', stuckN: '{n} kẹt', workers: '{n} trong ca', waiting: '{n} chờ', shipped7: '{n} việc xong trong 7 ngày',
  st_waiting: 'Đang chờ', st_running: 'Đang làm', st_stuck: 'Bị kẹt', st_gate: 'Chờ bạn duyệt', st_paused: 'Tạm dừng', st_done: 'Đã phát hành', ticket: 'Việc', state: 'Trạng thái', worker: 'Ai làm', activity: 'Hoạt động', updated: 'Đổi lúc',
  open: 'Mở việc', pause: 'Tạm dừng', resume: 'Chạy tiếp', cancel: 'Hủy việc', keep: 'Giữ lại', sure: 'Phiên đang làm không bị dừng. Bạn khôi phục lại được.', close: 'Đóng', session: 'Phiên', runs: 'Chạy ở', orca: 'Nhánh riêng trong Orca', directRun: 'Cửa sổ riêng, không thuộc đội', team: 'Đội', size: 'Cỡ', path: 'Đường đi', lastSeen: 'Hoạt động gần nhất', noSession: 'Chưa có phiên nào', unknownWhy: 'Phiên này không báo nó đang làm gì, nên không tính là đang làm hay bị kẹt.', noTicket: 'Phiên không gắn việc nào', noTickets: 'Phiên không gắn việc nào',
  flow: '7 ngày, so với 7 ngày trước', shipped: 'Đã phát hành', lead2: 'Từ lúc làm đến lúc xong', repair: 'Việc sửa lỗi', doneN: '{n} đã xong', was: 'trước: {v}', few: 'Còn ít, chưa kết luận',
  upkeep: 'Bảo dưỡng', upOn: 'Hằng tuần, {d}', upOff: 'Đang tắt', upNext: 'Lần tới {d}', upLast: 'Lần gần nhất: {d}', upNever: 'Chưa chạy lần nào', turnOn: 'Bật', turnOff: 'Tắt', runNow: 'Chạy một lần', upRunning: 'Đang tìm một thứ gây tốn kém', upWhat: 'Mỗi tuần tìm một thứ gây tốn kém, sửa nó rồi nhờ người khác soát.', upWarn: '{d}: agent tự làm, không hỏi lại. Bản sửa chờ bạn, chưa commit.',
  blueprint: 'Dây chuyền', bpSum: '{s} chặng, {g} cổng', ok: 'Đã kiểm, đạt', bad: '{n} lỗi', bad1: '1 lỗi', builtin: 'Mặc định có sẵn', roles: 'Vai', role: 'Vai', edits: 'Sửa', reviews: 'Soát', never: 'Không bao giờ', line: 'Dây chuyền', by: '{r} làm', person: 'Bạn', checkAt: 'bbs factory check, {t}', noProblems: 'Chặng nào cũng vào được, ra được, và mọi thay đổi đều có người khác soát.', yes: 'Có',
  emptyT: 'Nhà máy đã sẵn sàng', emptyB: 'Có việc đầu tiên là đèn sáng.', create: 'Thêm việc', idle: 'Đang yên', idleSub: 'Đèn sáng khi có phiên bắt đầu.', roomEmpty: 'Chưa có việc ở đây', upTo: 'Hiện {a} trên {b}', showRows: 'Xem cả {n}',
  leadLive: 'Đầu mối đang chạy', leadGone: 'Đầu mối mất từ {t}', leadGoneNow: 'Đầu mối đã mất', leadHeld: 'Đang giữ lại', tickets: '{n} việc', tickets1: '1 việc', startTeam: 'Lập đội', retire: 'Giải tán', noTeams: 'Chưa có đội', noTeamsB: 'Phiên tự chạy không cần đội. Lập đội khi giao cả một dự án.',
  sent: 'Đã gửi', failed: 'Không làm được', branchTo: 'hỏng thì quay lại {s}', oldStage: 'Trước ở “{s}”', newer: 'Nhà máy này cần bản xem mới hơn', moved: '{title} đã sang {stage}', movedN: '{n} việc đã sang chặng khác',
  p_unknown_field: 'Có một trường nhà máy không biết.', p_bad_yaml: 'Tệp không đúng cú pháp YAML.', p_missing_stage: 'Trỏ tới một chặng không tồn tại.', p_missing_role: 'Nêu một vai không tồn tại.', p_unreachable: 'Không có đường nào dẫn tới chặng này.', p_no_way_out: 'Từ chặng này không có đường đi tới cuối.', p_unreviewed_edit: 'Có đường đi tiếp mà ngoài người làm không ai xem thay đổi.', p_duplicate_step: 'Hai chặng cùng nhận một bước.', p_missing_default: 'Thiếu quy trình mặc định.',
};

export const DICTS: Record<'en' | 'vi', Record<Key, string>> = { en, vi };

export type Lang = keyof typeof DICTS;

export interface Words {
  (key: Key, values?: Record<string, string | number>): string;
  lang: Lang;
  /** text the host sent, in this language when it has it */
  l(x: Text | null | undefined): string;
  dur(ms: number): string;
  clock(iso: string): string;
  day(iso: string | null | undefined): string;
  problem(p: { code: string; text: Text }): string;
}

export function words(locale: string): Words {
  const lang: Lang = locale === 'vi' ? 'vi' : 'en', tag = lang === 'vi' ? 'vi-VN' : 'en-GB';
  const t = ((key, values) => (DICTS[lang][key] ?? String(key)).replace(/\{(\w+)\}/g, (_, n) => String(values?.[n] ?? ''))) as Words;
  t.lang = lang;
  t.l = x => (x == null ? '–' : typeof x === 'string' ? x : (lang === 'vi' && x.vi) || x.en);
  t.dur = ms => {
    const s = Math.max(0, Math.round(ms / 1000));
    return s < 60 ? t('u_s', { n: s }) : s < 3600 ? t('u_m', { n: Math.floor(s / 60) }) : s < 172800 ? t('u_h', { n: Math.floor(s / 3600) }) : t('u_d', { n: Math.floor(s / 86400) });
  };
  t.clock = iso => new Date(iso).toLocaleTimeString(tag, { hour: '2-digit', minute: '2-digit' });
  t.day = iso => (iso ? new Date(iso).toLocaleDateString(tag, { weekday: 'short', day: 'numeric', month: 'short' }) : '–');
  t.problem = p => {
    const key = `p_${p.code}` as Key;
    /* the host's own words are the most exact; the code covers a language it did not send */
    const sent = typeof p.text === 'object' ? (lang === 'vi' ? p.text.vi : p.text.en) : lang === 'en' ? p.text : undefined;
    return sent || DICTS[lang][key] || t.l(p.text);
  };
  return t;
}
