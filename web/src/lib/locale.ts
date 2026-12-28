// The factory floor speaks English or Vietnamese; the shell stays English. The
// person's choice is remembered, and `?lang=` in the address overrides it for as
// long as the page is open.

import { useSyncExternalStore } from 'react';
import { param, withParams } from './routes';

export type Locale = 'en' | 'vi';

export const LANGUAGES = [
  { key: 'en', label: 'EN', title: 'Factory floor in English' },
  { key: 'vi', label: 'VI', title: 'Factory floor in Vietnamese' },
];

const KEY = 'bbs:lang';
const subscribers = new Set<() => void>();
let asked: Locale | null = null;
/* for a browser that refuses storage */
let chosen: Locale = 'en';

function readLocale(): Locale {
  const lang = param(window.location.hash, 'lang');
  if (lang === 'en' || lang === 'vi') asked = lang;
  if (asked) return asked;
  try {
    const stored = localStorage.getItem(KEY);
    return stored === 'vi' || stored === 'en' ? stored : chosen;
  } catch {
    return chosen;
  }
}

export function chooseLocale(locale: Locale): void {
  asked = null;
  chosen = locale;
  try {
    localStorage.setItem(KEY, locale);
  } catch {
    // the choice lasts as long as the page
  }
  // an address that names a language would undo the choice on the next render
  if (param(window.location.hash, 'lang')) history.replaceState(null, '', withParams(window.location.hash, { lang: locale }));
  subscribers.forEach(changed => changed());
}

function subscribe(changed: () => void) {
  subscribers.add(changed);
  return () => { subscribers.delete(changed); };
}

export function useLocale(): Locale {
  return useSyncExternalStore(subscribe, readLocale);
}
