import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useReducer,
  type Dispatch,
  type ReactNode,
} from 'react';
import type { Snapshot } from '../lib/data';
import {
  filterReducer,
    mergeFilterQuery,
  normalizeProjectState,
  parseFilterQuery,
  serializeFilter,
  type FilterAction,
  type FilterState,
  namesFilter,
} from '../lib/filter';
import { parseHash, replaceHashQuery } from '../lib/hash';

interface FilterContextValue {
  state: FilterState;
  dispatch: Dispatch<FilterAction>;
}

const FilterContext = createContext<FilterContextValue | null>(null);

/** The last chosen project; the address outranks it. */
const PROJECT_KEY = 'bbs:project';

function remembered(): string {
  try {
    return localStorage.getItem(PROJECT_KEY) || 'all';
  } catch {
    return 'all';
  }
}

function deriveInitialState(projects: readonly string[]): FilterState {
  const { query } = parseHash(window.location.hash);
  return normalizeProjectState(parseFilterQuery(query, remembered()), projects);
}

export function FilterProvider({
  children,
  projects,
}: {
  children: ReactNode;
  projects: Snapshot['projects'];
}) {
  const projectSlugs = useMemo(() => Object.keys(projects).sort(), [projects]);
  const [storedState, reduce] = useReducer(
    filterReducer,
    undefined,
    () => deriveInitialState(projectSlugs),
  );
  const state = useMemo(
    () => normalizeProjectState(storedState, projectSlugs),
    [storedState, projectSlugs],
  );
  const dispatch = useCallback<Dispatch<FilterAction>>((action) => {
    const next = normalizeProjectState(filterReducer(state, action), projectSlugs);
    reduce({ type: 'replace', payload: next });
  }, [state, projectSlugs]);

  // Keep state and URL canonical when snapshot projects change or filters update.
  useEffect(() => {
    if (state.project !== storedState.project) {
      reduce({ type: 'replace', payload: state });
    }
    const { query } = parseHash(window.location.hash);
    replaceHashQuery(mergeFilterQuery(query, state));
    if (state.project) {
      try {
        localStorage.setItem(PROJECT_KEY, state.project);
      } catch { /* storage is off: the address still keeps it */ }
    }
  }, [state, storedState]);

  // Sync from hash (e.g., user pastes deep-link URL).
  // Empty-query nav (in-app ticket link clicks, sidebar nav without project=,
  // window.location.hash assignments) preserves current filter state and
  // re-writes the URL to include it. Without this, parseFilterQuery('', default)
  // would reset state on every empty-query transition,
  // making the project flip whenever any link omits ?project=.
  // Explicit ?project=all still clears (parsed as project='all'); deep-links
  // with empty query intentionally inherit the current session's project.
  useEffect(() => {
    const onHashChange = () => {
      const { query } = parseHash(window.location.hash);
      // `?tab=` and `?focus=` alone say nothing about the filters: keep them.
      if (!namesFilter(query)) {
        replaceHashQuery(mergeFilterQuery(query, state));
        return;
      }
      const incoming = normalizeProjectState(
        parseFilterQuery(query, state.project),
        projectSlugs,
      );
      const serialized = serializeFilter(state);
      const incomingSerial = serializeFilter(incoming);
      if (incomingSerial === serialized) {
        const canonicalQuery = mergeFilterQuery(query, incoming);
        if (query !== canonicalQuery) replaceHashQuery(canonicalQuery);
        return;
      }
      dispatch({ type: 'replace', payload: incoming });
    };
    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  }, [state, projectSlugs, dispatch]);
  return (
    <FilterContext.Provider value={{ state, dispatch }}>
      {children}
    </FilterContext.Provider>
  );
}

export function useFilter(): FilterContextValue {
  const ctx = useContext(FilterContext);
  if (!ctx) throw new Error('useFilter must be used inside <FilterProvider>');
  return ctx;
}

// Non-throwing variant for components rendered both inside and outside the
// provider (e.g. Layout in the no-snapshot fallback path).
export function useFilterOptional(): FilterContextValue | null {
  return useContext(FilterContext);
}
