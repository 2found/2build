"""No-model dry run: instruction boundaries plus real CLI artifact round trips.

These fixtures do not execute a model, product QA or release actions. They prove
that the documented producer schema/commands are consumable by the next skill.
"""
import json
import os
from pathlib import Path
import re
import shlex
import subprocess

import pytest

ROOT = Path(__file__).resolve().parents[1]
SKILLS = ROOT / '.claude/skills'


def skill(name):
    return (SKILLS / name / 'SKILL.md').read_text()


def test_orca_transport_is_owned_and_injected_only_by_team():
    # Other skills may name Orca as a host; its commands and worker protocol
    # stay under team/ (worktrees.md owns the one worktree-creation mention).
    for path in SKILLS.rglob('*.md'):
        rel = path.relative_to(SKILLS)
        if rel.parts[0] in ('team', 'foreman') or rel.as_posix() == 'references/worktrees.md':
            continue
        assert not re.search(r'worker_done|skills/orchestration|`orca [a-z]',
                             path.read_text(), re.IGNORECASE), path
    assert 'references/worker-lifecycle.md' in skill('team')
    adapter = (SKILLS / 'team/references/worker-lifecycle.md').read_text()
    for contract in ('SPAWNED=true', 'AGENT_ROLE=orca',
                     'bbs team task ask', 'bbs team task done',
                     'Send no status messages',
                     'whole Dispatch, not each nested skill'):
        assert contract in adapter


def test_qa_surface_ownership_and_blocked_coverage():
    qa = skill('qa')
    assert 'Foreman' not in qa
    # QA takes the shared-surface lease itself and releases it on every outcome.
    assert 'bbs ticket surface acquire' in qa
    assert '`surface release` on every outcome' in qa
    assert "committing them stays the invoking workflow's job" in qa
    assert '`VERDICT: FAIL` always pairs with `STATUS: BLOCKED`' in qa
    assert '`DONE_WITH_CONCERNS` is only for nonblocking residuals' in qa
    worktrees = (SKILLS / 'references/worktrees.md').read_text()
    assert 'Work stays **uncommitted**' in worktrees
    assert 'set-verdict --skill qa`' not in worktrees


@pytest.fixture(scope='session')
def binary(tmp_path_factory):
    path = tmp_path_factory.mktemp('handoff-bin') / 'bbs'
    subprocess.run(['go', 'build', '-o', str(path), './cmd/bbs'], cwd=ROOT, check=True)
    return path


@pytest.fixture
def repo(tmp_path, binary):
    path = tmp_path / 'repo'
    path.mkdir()
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(('BABYSIT_', 'BBS_'))}
    env.update(HOME=str(tmp_path / 'home'), BABYSIT_HOME=str(tmp_path / 'state'),
               BABYSIT_STATE_DIR=str(tmp_path / 'state'),
               BABYSIT_PROJECT_HOME=str(tmp_path / 'state/projects/dry-run'),
               BABYSIT_ANALYTICS_DIR=str(tmp_path / 'analytics'),
               GIT_CONFIG_NOSYSTEM='1')
    Path(env['HOME']).mkdir()

    def run(*args, check=True):
        return subprocess.run([str(binary) if args[0] == 'bbs' else args[0], *args[1:]],
                              cwd=path, env=env, capture_output=True, text=True, check=check)
    run('git', 'init', '-qb', 'main')
    run('git', 'config', 'user.email', 'fixture@example.invalid')
    run('git', 'config', 'user.name', 'Contract fixture')
    (path / 'app.txt').write_text('baseline\n')
    run('git', 'add', 'app.txt')
    run('git', 'commit', '-qm', 'baseline')
    return path, env, run


def attach(repo):
    _, env, run = repo
    env['BABYSIT_TICKET'] = 'dry-run'
    run('bbs', 'ticket', 'init')
    return run


def test_documented_handoff_command_round_trip(repo, tmp_path):
    run = attach(repo)
    doc = (SKILLS / 'references/handoff-contracts.md').read_text()
    command = next(line for line in doc.splitlines() if line.startswith('bbs ticket add-handoff '))
    brief = tmp_path / 'implement-brief.md'
    brief.write_text('SUMMARY: fixture\nFILES: app.txt\nAPPROACH: bounded edit\n'
                     'BLAST_RADIUS: file reader\n\n## Deviations\nnone\n')
    command = command.replace('<skill>', 'implement').replace('<status>', 'DONE')
    command = command.replace('<brief-path>', str(brief))
    result = run(*shlex.split(command))
    consumed = Path(run('bbs', 'ticket', 'path', 'handoff', '--skill', 'implement',
                        '--latest', '--read').stdout.strip())
    assert consumed == Path(result.stdout.strip())
    assert consumed.read_text() == brief.read_text()


def test_plan_is_persisted_for_autopilot_and_implement(repo, tmp_path):
    # The write recipe is owned by ticket-layout.md; plan-draft links to it.
    assert 'ticket-layout.md' in skill('plan-draft')
    producer = (SKILLS / 'references/ticket-layout.md').read_text()
    for contract in ('bbs ticket path plan --write', 'set-pointer plan',
                     'set-verdict  --skill plan-draft'):
        assert contract in producer
    run = attach(repo)
    assert 'bbs ticket path design --write' in skill('design-ui')
    design = Path(run('bbs', 'ticket', 'path', 'design', '--write').stdout.strip())
    design.write_text('Design: fixture\nPrototype: supplied fixture\n')
    run('bbs', 'ticket', 'set-pointer', 'design', str(design))
    assert Path(run('bbs', 'ticket', 'path', 'design', '--read').stdout.strip()) == design
    plan = Path(run('bbs', 'ticket', 'path', 'plan', '--write').stdout.strip())
    plan.write_text('# Plan\n**Goal:** fixture\n**Verify:** inspect app.txt\n')
    run('bbs', 'ticket', 'set-pointer', 'plan', str(plan))
    verdict = tmp_path / 'plan-verdict.md'
    verdict.write_text('STATUS: DONE\nVERDICT: PLANNED(S)\nPLAN: ' + str(plan) + '\n')
    run('bbs', 'ticket', 'set-verdict', '--skill', 'plan-draft', '--body-file', str(verdict))
    assert run('bbs', 'ticket', 'verdict-status', '--skill', 'plan-draft').stdout.strip() == 'DONE'
    assert Path(run('bbs', 'ticket', 'path', 'plan', '--read').stdout.strip()).read_text() == plan.read_text()


def test_implement_publishes_qa_inputs():
    producer, consumer = skill('implement'), skill('qa')
    contract = (SKILLS / 'references/handoff-contracts.md').read_text()
    for field in ('SUMMARY', 'FILES', 'APPROACH', 'BLAST_RADIUS'):
        assert field in contract
    assert 'bbs ticket add-handoff --skill <skill> --status' in contract
    assert '## Deviations' in producer
    assert '`## Deviations`' in consumer
    assert 'path handoff --skill implement --latest --read' in consumer


def test_plan_and_implement_report_unprompted_decisions():
    for name in ('plan-draft', 'implement'):
        text = skill(name)
        assert 'keep a running list of the taste and design decisions' in text
        assert '## Decisions' in text and 'Also considered:' in text
    builder = (SKILLS / 'autopilot/workflows/builder.md').read_text()
    assert '`## Decisions`' in builder


def test_review_emits_gate_report_not_just_findings(repo, tmp_path):
    run = attach(repo)
    raw = tmp_path / 'raw.md'
    raw.write_text('STATUS: DONE\nVERDICT: PASS\nSUMMARY: fixture\n'
                   'FINDINGS: none\nFIXED: none\nRISK_AREAS: file reader\n')
    # A report is never a gate verdict: only the verification producer writes
    # verdicts/review-pr.md, so even a complete status block is refused here.
    refused = run('bbs', 'ticket', 'set-verdict', '--skill', 'review-pr',
                  '--body-file', str(raw), check=False)
    assert refused.returncode == 2
    assert 'bbs autopilot verification begin --gate review-pr' in refused.stderr
    assert run('bbs', 'ticket', 'verdict-status', '--skill', 'review-pr').stdout.strip() == 'none'
    run('bbs', 'ticket', 'set-review', '--skill', 'review-pr', '--body-file', str(raw))
    path = Path(run('bbs', 'ticket', 'path', 'review', '--skill', 'review-pr', '--read').stdout.strip())
    assert path.read_text() == raw.read_text()


@pytest.mark.parametrize('name', ['implement', 'qa', 'review-pr'])
def test_standalone_without_ticket_plan_origin_or_clean_tree(name, repo):
    text = skill(name)
    path, env, run = repo
    (path / 'app.txt').write_text('local change\n')
    (path / 'new.txt').write_text('untracked\n')
    assert run('git', 'remote').stdout == ''
    assert run('bbs', 'ticket', 'resolve', check=False).returncode != 0
    # The documented no-origin fallback reads the dirty checkout without mutations.
    assert 'local change' in run('git', 'diff', 'HEAD').stdout
    assert 'new.txt' in run('git', 'ls-files', '--others', '--exclude-standard').stdout
    assert run('git', 'branch', '--show-current').stdout.strip() == 'main'
    assert not list(Path(env['BABYSIT_PROJECT_HOME']).glob('tickets/*'))
    if name == 'qa':
        assert 'Missing docs are not a gate' in text


def test_qa_report_is_persisted_but_never_opens_the_gate(repo, tmp_path):
    text = skill('qa')
    assert 'set-review --skill qa' in text
    assert 'verification begin --gate qa' in text
    run = attach(repo)
    report = tmp_path / 'qa-report.md'
    report.write_text('STATUS: DONE\nVERDICT: PASS\nSUMMARY: synthetic contract fixture\n'
                      'SOURCES: fixture requirement\n'
                      'RUBRIC: flow=B boundary=B regression=B data=N/A compat=N/A '
                      'security=N/A a11y=N/A perf=N/A freshness=A\n'
                      'EVIDENCE: CLI e2e contract fixture, not a product test\n'
                      'CLEANUP: no owned processes\n')
    run('bbs', 'ticket', 'set-review', '--skill', 'qa', '--body-file', str(report))
    assert run('bbs', 'ticket', 'set-verdict', '--skill', 'qa', '--body-file', str(report),
               check=False).returncode == 2
    readiness = json.loads(run('bbs', 'ticket', 'readiness', '--action', 'review', '--json').stdout)
    assert not readiness['data']['ready']
    assert 'qa:missing' in readiness['data']['reason_codes']


def test_v2_projection_preserves_full_review_for_qa(repo, tmp_path):
    run = attach(repo)
    path, env, _ = repo
    for kind in ('requirement', 'plan'):
        output = Path(run('bbs', 'ticket', 'path', kind, '--write').stdout.strip())
        output.write_text(f'{kind}: contract fixture\n')
    run('bbs', 'autopilot', 'checkpoint', '--ticket', 'dry-run', '--workflow', 'builder',
        '--step', 'run', '--status', 'in_progress')
    report = tmp_path / 'review.md'
    report.write_text('STATUS: DONE\nVERDICT: PASS\nFINDINGS: none\n'
                      'FIXED: none\nRISK_AREAS: fixture input parser\n')
    run('bbs', 'ticket', 'set-review', '--skill', 'review-pr', '--body-file', str(report))
    attempt = json.loads(run('bbs', 'autopilot', 'verification', 'begin', '--gate', 'review-pr',
                             '--owner', 'fixture', '--handle', 'fixture-session',
                             '--transport', 'fixture', '--harness', 'fixture').stdout)['data']['id']
    # Real read-only check on the fixture, with its real stdout retained as the log.
    check = run('git', 'show', 'HEAD:app.txt')
    log = tmp_path / 'check.log'
    log.write_text(check.stdout)
    result = tmp_path / 'results.json'
    result.write_text(json.dumps({'checks': [{'argv': ['git', 'show', 'HEAD:app.txt'],
                                              'cwd': str(path), 'exit_code': check.returncode,
                                              'log_path': str(log)}],
                                  'unresolved_findings': [], 'limitations': []}))
    run('bbs', 'autopilot', 'verification', 'record', '--attempt', attempt, '--file', str(result))
    projection = Path(run('bbs', 'ticket', 'path', 'verdict', '--skill', 'review-pr', '--read').stdout.strip())
    full = Path(run('bbs', 'ticket', 'path', 'review', '--skill', 'review-pr', '--read').stdout.strip())
    assert 'RISK_AREAS:' not in projection.read_text()
    assert full.read_text() == report.read_text()
    assert 'path review --skill review-pr --read' in skill('qa')
    assert 'bbs ticket set-review --skill <review-pr|qa> --body-file' in skill('autopilot')


def test_workflows_never_replace_reports_with_empty_verdicts(repo, tmp_path):
    run = attach(repo)
    report = tmp_path / 'review.md'
    report.write_text('STATUS: DONE\nVERDICT: PLANNED(S)\n')
    run('bbs', 'ticket', 'set-verdict', '--skill', 'plan-draft', '--body-file', str(report))
    # A bare write really does erase a valid status, so examples must carry a body.
    run('bbs', 'ticket', 'set-verdict', '--skill', 'plan-draft')
    assert run('bbs', 'ticket', 'verdict-status', '--skill', 'plan-draft').stdout.strip() == 'none'
    for path in (SKILLS / 'autopilot/workflows').glob('*.md'):
        for command in re.findall(r'`([^`]*bbs ticket set-verdict[^`]*)`', path.read_text()):
            assert '--body-file ' in command, (path, command)
