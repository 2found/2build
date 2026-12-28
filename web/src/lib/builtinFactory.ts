/* The built-in line, for the views that have no project's own: all projects at
   once, a snapshot without factory blocks, the first paint. The owner of these
   facts is internal/factory/default/*.yaml; factory.test.ts holds the two together. */
import type { FactorySnapshot } from '../factory/contract';

type Factory = FactorySnapshot['factory'];

const L = (en: string, vi: string) => ({ en, vi });

const role = (id: string, en: string, vi: string, edits: string[], never: [string, string], reviews = false) =>
  ({ id, label: L(en, vi), edits, reviews, never: [L(...never)] });

const stage = (id: string, en: string, vi: string, next: string[], roleId?: string, fail?: string) =>
  ({ id, label: L(en, vi), next, ...(roleId ? { role: roleId } : {}), ...(fail ? { fail } : {}) });

export const BUILTIN: Omit<Factory, 'name' | 'check'> = {
  source: null,
  roles: [
    role('brief', 'Analyst', 'Người viết yêu cầu', ['requirement.md'], ['Edits code', 'Sửa mã']),
    role('design', 'Designer', 'Người thiết kế', ['design.md', 'prototype.html'], ['Edits code', 'Sửa mã']),
    role('plan', 'Planner', 'Người lập kế hoạch', ['plan.md'], ['Edits code', 'Sửa mã']),
    role('build', 'Builder', 'Người làm', ['**'], ['Reviews its own change', 'Tự soát việc của mình']),
    role('join', 'Integrator', 'Người ghép', ['**'], ['Adds new scope', 'Thêm việc ngoài phạm vi']),
    role('review', 'Reviewer', 'Người soát', ['**'], ['Skips a finding in silence', 'Bỏ qua lỗi mà không nói'], true),
    role('qa', 'Tester', 'Người kiểm thử', ['**'], ['Passes without evidence', 'Cho qua khi chưa có bằng chứng'], true),
    { ...role('release', 'Releaser', 'Người phát hành', [], ['Ships without your go', 'Phát hành khi bạn chưa đồng ý']), records: ['VERSION', 'CHANGELOG.md'] },
  ],
  stages: [
    stage('intake', 'Intake', 'Chờ làm', ['brief', 'build', 'review']),
    stage('brief', 'Brief', 'Yêu cầu', ['design', 'plan', 'build'], 'brief'),
    stage('design', 'Design', 'Thiết kế', ['plan'], 'design'),
    stage('plan', 'Plan', 'Kế hoạch', ['build'], 'plan'),
    stage('build', 'Build', 'Làm', ['assemble', 'review'], 'build'),
    stage('assemble', 'Assemble', 'Ghép', ['review'], 'join'),
    stage('review', 'Review', 'Soát', ['qa', 'build'], 'review', 'build'),
    stage('qa', 'QA', 'Kiểm thử', ['release', 'build'], 'qa', 'build'),
    stage('release', 'Release', 'Phát hành', [], 'release'),
  ],
  gates: [
    { id: 'design-go', after: 'plan', label: L('Design approval', 'Duyệt thiết kế') },
    { id: 'release-go', after: 'qa', label: L('Release go', 'Đồng ý phát hành') },
  ],
};
