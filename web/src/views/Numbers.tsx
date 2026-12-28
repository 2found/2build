// Numbers: flow, the company loop and skill runs, each at its own `?tab=`.

import { Area } from '../components/Segmented';
import type { Snapshot } from '../lib/data';
import { NUMBERS_TABS, tabOf } from '../lib/routes';
import { Analytics } from './Analytics';
import { Company } from './Company';
import { Flow } from './Flow';

export function Numbers({ snapshot }: { snapshot: Snapshot }) {
  const tab = tabOf(window.location.hash, NUMBERS_TABS);
  return (
    <Area title="Numbers" route="#/numbers" tab={tab} tabs={[['flow', 'Flow'], ['company', 'Company'], ['skills', 'Skills']]}>
      {tab === 'flow' && <Flow snapshot={snapshot} />}
      {tab === 'company' && <Company snapshot={snapshot} />}
      {tab === 'skills' && <Analytics snapshot={snapshot} />}
    </Area>
  );
}
