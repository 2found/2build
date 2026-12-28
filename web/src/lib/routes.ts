// The dashboard's addresses: five areas, their sub-views in `?tab=`, and where
// every address an older dashboard wrote lands now. Pure: hash in, hash out,
// and a parameter it does not set is left exactly as it was written.

export const FLOOR_TABS = ['floor', 'list', 'teams', 'setup'] as const;
export const PLAN_TABS = ['list', 'board', 'milestones'] as const;
export const NUMBERS_TABS = ['flow', 'company', 'skills'] as const;
export const LOG_TABS = ['all', 'tickets', 'decisions', 'skills', 'journal'] as const;

export type Area = 'factory' | 'tickets' | 'plan' | 'numbers' | 'log';

/* `#/live` merged into the home page in v1.66; the rest moved under the five areas. */
const MOVED: Record<string, [route: string, tab?: string]> = {
  '#/live': ['#/'],
  '#/needs': ['#/'],
  '#/foremen': ['#/', 'teams'],
  '#/settings': ['#/', 'teams'],
  '#/milestones': ['#/plan', 'milestones'],
  '#/company': ['#/numbers', 'company'],
  '#/analytics': ['#/numbers', 'skills'],
  '#/timeline': ['#/log', 'tickets'],
  '#/decisions': ['#/log', 'decisions'],
  '#/skill-events': ['#/log', 'skills'],
};

function split(hash: string): { route: string; parts: string[] } {
  const at = hash.indexOf('?');
  return at < 0 ? { route: hash, parts: [] } : { route: hash.slice(0, at), parts: hash.slice(at + 1).split('&').filter(Boolean) };
}

const keyOf = (part: string) => part.split('=')[0];

export function param(hash: string, key: string): string | null {
  return new URLSearchParams(split(hash).parts.join('&')).get(key);
}

/** A ticket's address. `in` names its project without selecting it: ids repeat,
 *  and Back returns to what was selected. */
export function ticketHref(project: string, ticket: string): string {
  return `#/tickets/${encodeURIComponent(ticket)}?in=${encodeURIComponent(project)}`;
}

/** `hash` with these parameters set (first, in the order given) or, when empty, removed. */
export function withParams(hash: string, set: Record<string, string | null | undefined>): string {
  const { route, parts } = split(hash);
  const added = Object.entries(set).flatMap(([k, v]) => (v ? [`${k}=${encodeURIComponent(v)}`] : []));
  const query = [...added, ...parts.filter(p => !(keyOf(p) in set))].join('&');
  return query ? `${route}?${query}` : route;
}

/** A link that keeps the person where they are: the selected project and the
 *  language. All projects is not written: naming a project resets the filters. */
export function keep(to: string, from: string, project: string | null = param(from, 'project')): string {
  return withParams(to, {
    ...(param(to, 'project') ? {} : { project: project === 'all' ? null : project }),
    ...(param(to, 'lang') ? {} : { lang: param(from, 'lang') }),
  });
}

/** The new address of an old one; any other hash comes back unchanged. */
export function redirect(hash: string): string {
  if (!hash || hash === '#') return '#/';
  const { route, parts } = split(hash);
  const path = route.length > 2 ? route.replace(/\/+$/, '') : route;
  const milestone = path.startsWith('#/milestones/') ? path.slice('#/milestones/'.length) : '';
  const moved = MOVED[milestone ? '#/milestones' : path];
  if (!moved) return hash;
  const [to, tab] = moved;
  const drop = [...(tab ? ['tab'] : []), ...(milestone ? ['id'] : [])];
  const query = [
    ...(tab ? [`tab=${tab}`] : []),
    ...(milestone ? [`id=${milestone}`] : []),
    ...parts.filter(p => !drop.includes(keyOf(p))),
  ].join('&');
  return query ? `${to}?${query}` : to;
}

/** The sub-view the address names; an unknown or missing one is the first. */
export function tabOf<T extends string>(hash: string, tabs: readonly T[]): T {
  const asked = param(hash, 'tab');
  return tabs.find(t => t === asked) ?? tabs[0];
}

export function areaOf(hash: string): Area | null {
  const { route } = split(hash);
  if (route === '' || route === '#' || route === '#/') return 'factory';
  if (route === '#/tickets' || route.startsWith('#/tickets/')) return 'tickets';
  if (route === '#/plan') return 'plan';
  if (route === '#/numbers') return 'numbers';
  if (route === '#/log') return 'log';
  return null;
}
