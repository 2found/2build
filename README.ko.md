<h1><picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/2factory-wordmark-dark.svg">
  <img src="assets/2factory-wordmark.svg" alt="2factory" width="272" height="60">
</picture></h1>

[English](README.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | 한국어

![가상의 ticket이 놓인 2factory 공장: 각 단계는 방, 실행 중인 세션은 일하는 털뭉치이며, 처리할 일이 목록으로 보입니다.](docs/assets/2factory-floor.png)

**코드는 coding agent가 씁니다. 2factory는 그 일을 끝까지 마치게 합니다.**

원하는 것을 한 문장으로 말하고 프로토타입을 눌러 보세요. agent가 코드를 쓰고, 리뷰하고, 고치고, 테스트합니다. 바로 써 볼 수 있는 결과와 무엇을 확인했는지에 대한 기록을 받습니다.

**[prompt 하나로 시작](#설치) · [문서(영어)](https://2found.dev/docs/2build/) · [블로그](https://2found.dev/blog/)**

오픈 소스(MIT). **Claude Code, Codex, Antigravity, OMP, Grok**과 Claude Code skills를 지원하는 coding agent에서 쓸 수 있습니다.

## 무엇이 달라지나요

| 지금 | 2factory를 쓰면 |
|------|---------------|
| 테스트, 리뷰, 수정을 agent에게 계속 일러 줘야 합니다. | agent가 그 단계까지 스스로 진행합니다. |
| 코드가 다 나온 뒤에야 잘못 이해했다는 걸 압니다. | 먼저 프로토타입을 눌러 보고, 코드를 쓰기 전에 바로잡습니다. |
| "완료"는 agent의 말뿐입니다. | 실행한 검사가 함께 옵니다. 못 한 검사가 있으면 무엇을 왜 못 했는지 알려 줍니다. |
| 다시 시작하면 흐름이 끊깁니다. | 계획과 진행 상황이 저장되어 멈춘 곳에서 이어 갑니다. |

<a id="설치"></a>

## prompt 하나로 시작

coding agent에 아래 내용을 붙여 넣으세요:

```text
지금 사용 중인 coding agent에 2factory를 설치해 주세요.
https://raw.githubusercontent.com/2found/2build/main/docs/install.md 를 따르세요.
bbs 명령과 skills가 모두 작동하는지 확인하고, 빠진 것이 있으면
성공했다고 하지 말고 무엇이 빠졌는지 알려 주세요.
그다음 재시작이 필요한지, 첫 작업에 정확히 무엇을 입력해야 하는지 알려 주세요.
```

지금 쓰는 agent와 요금제를 그대로 씁니다. 2factory용 계정은 따로 필요 없습니다. agent의 일반 이용 요금은 그대로 적용됩니다.

<details>
<summary>직접 명령을 실행하고 싶다면</summary>

macOS 또는 Linux에서 Homebrew로:

```bash
brew tap 2found/2build https://github.com/2found/2build
brew install 2found/2build/bbs
bbs install
```

설치한 뒤 agent를 재시작하세요. [Grok과 다른 agent](docs/install.md#grok-and-other-compatible-agents), [Homebrew가 없는 경우](docs/install.md#release-archives-macos-or-linux), Windows(WSL 사용)는 [설치 안내](docs/install.md)(영어)에 있습니다.

</details>

<a id="autopilot-하나의-ticket"></a>

## 첫 작업

agent에서 프로젝트를 열고 원하는 것을 평소 말투로 입력하세요:

```text
/bbs:autopilot "고객이 검색을 저장해 두고 나중에 다시 쓸 수 있게 해 줘"
```

1. **먼저 봅니다.** agent가 계획을 보여 주고, 화면이 있는 작업이면 눌러 볼 수 있는 프로토타입도 보여 줍니다. 작은 화면은 5분 정도가 목표이며 작업과 model에 따라 달라집니다.
2. **승인하거나 바꿀 점을 말합니다.** 승인 전에는 만들지 않습니다.
3. **나머지는 agent가 합니다.** 코드를 쓰고, 리뷰하고, 고치고, 테스트합니다.
4. **결과를 써 봅니다.** 변경 내용은 프로젝트 안에 있고 아직 commit되지 않았으니, 남길지는 당신이 정합니다. push하거나 공개하지 않습니다.

처음에는 테스트처럼 결과를 확인할 방법이 있는 프로젝트에서 작은 일을 골라 보세요.

<details>
<summary>Codex, OMP와 다른 agent</summary>

| Agent | 입력 |
|-------|------|
| Claude Code, Grok | `/bbs:autopilot "…"` |
| Codex | `$bbs:autopilot "…"` |
| OMP | `/autopilot "…"` |
| Antigravity 등 | 설치된 `autopilot` skill을 작업에 쓰라고 요청 |

자주 쓰는 옵션: `--stop-after=plan`은 계획이 나오면 멈춥니다. `--auto`는 묻지 않습니다. agent가 스스로 계획을 승인하고 끝나거나 막힐 때까지 진행합니다. 재시작한 뒤에는 마지막 메시지의 ticket ID를 주면 이어서 합니다.

</details>

## 공장이 지금 하는 일 보기

```bash
bbs dashboard
```

첫 화면은 공장의 단면도입니다. 워크플로의 각 단계는 방, 실행 중인 agent 세션은 일하는 털뭉치, ticket은 상자입니다. 당신이 처리해야 할 일이 맨 먼저 보입니다. 저장된 상태가 바뀌지 않으면 아무것도 움직이지 않고, `bbs`가 모르는 것은 알 수 없음으로 표시합니다.

- **직접 정하는 단계.** `.babysit/factory/`에 역할, 단계, 사람에게 묻는 지점을 적고 `bbs factory check`를 실행합니다. 이 파일은 공장 그림을 바꿀 뿐 agent가 일하는 방식은 바꾸지 않습니다.
- **흐름 지표.** `bbs factory flow`는 최근 7일과 그 전 7일을 비교합니다. 기본 브랜치에 반영된 변경 수, 첫 commit부터 반영까지 걸린 시간, 수정 작업의 비율입니다.
- **정기 정비.** `bbs factory upkeep on`을 켜면 agent가 매주 비용이 큰 문제 하나를 고칩니다. 기본값은 꺼짐입니다. agent는 허락을 묻지 않고 혼자 작업하며, 수정 내용은 commit하지 않은 채 남깁니다.

[Factory 파일, flow, upkeep](docs/factory.md)(영어)

## 아이디어만 있나요?

빈 폴더를 열고 아이디어를 입력하세요. 없으면 비워 두세요. agent가 당신에 대해 물어본 뒤 세 가지를 제안합니다.

```text
/bbs:autopilot "요가원 예약 페이지"
```

많아야 세 가지 질문에 답하면 눌러 볼 수 있는 프로토타입이 나옵니다. 그다음부터는 `/bbs:autopilot`만 입력하면 늘 다음 단계를 진행합니다:

1. **사람들에게 보여 주기.** 프로토타입을 담은 페이지, 게시글 두 개, 짧은 영상용 명령을 준비합니다. 페이지는 당신이 동의해야 공개되고, 게시는 당신이 합니다.
2. **반응에서 배우기.** 숫자와 댓글을 가져오면, 게시 전에 정한 목표와 비교해 만들기, 고치기, 멈추기 중 하나를 권합니다.
3. **제대로 만들기.** 테스트를 거친 [starter](docs/starters.md)로 제품을 세우고, 이후 실행할 때마다 기능을 하나씩 더합니다.
4. **공개하기.** `/bbs:release`를 실행하세요. 무엇을 만들고 비용이 얼마인지 먼저 알려 줍니다.

급하다면 프로토타입을 본 뒤 바로 만들기를 골라도 됩니다.

## 오늘은 무엇이 필요한가요?

| 하고 싶은 일 | 입력 |
|--------------|------|
| 기능 추가, 버그 수정 | `/bbs:autopilot "<원하는 것>"` |
| 만들기 전에 화면 먼저 써 보기 | `/bbs:design-ui "<화면>"` |
| 앱이 느린 이유 찾기 | `/bbs:perf-audit` |
| 코드에서 비용이 큰 문제 하나 정리하기 | `/bbs:autopilot upkeep` |
| 공개하기 | `/bbs:release` |
| 짧은 마케팅 영상 만들기 | `/bbs:marketing-video "<목표>"` |
| 프로젝트 전체 맡기기 | `/bbs:team "<프로젝트>"` |

[모든 명령](docs/skills.md)(영어)

실제 사례: 2found의 제품 2novel은 대량 취소가 한 번 있은 뒤 약 4분 동안 멈췄습니다. `/bbs:perf-audit`가 찾은 원인은 환불 코드였고, 앱 자체는 CPU 코어 하나의 약 1%만 쓰고 있었습니다. 고친 뒤 멈춤은 약 15초로 줄었고 서버를 키우지 않았습니다. 다시 측정하면서 다음 원인도 찾았습니다. [사례 읽기](docs/performance-and-architecture.md#a-real-case)(영어)

<a id="foreman-설정"></a>
<a id="foreman-여러-ticket으로-구성된-프로젝트"></a>
<a id="team"></a>

## 프로젝트 전체 맡기기

`/bbs:team`은 고용한 제품 팀처럼 일합니다. 두 번만 만나면 됩니다:

1. **처음에** 무엇을 만들지 확인하고, 제품 전체의 프로토타입이 포함된 디자인을 승인합니다.
2. **마지막에** 완성된 제품을 써 보고 공개를 승인하거나 바꿀 점을 말합니다.

그 사이에는 팀이 단계별로 디자인, 개발, 리뷰, 테스트를 하며 당신을 거의 찾지 않습니다. Autopilot보다 비용이 더 들고 [Orca](https://www.onorca.dev)가 필요합니다. Autopilot으로 시작하고, 큰 프로젝트에서 손을 떼고 싶을 때 Team으로 옮기세요. [Team이 일하는 방식](docs/team.md)(영어)

## 알아 두면 좋은 점

- **결정은 당신이 합니다.** Autopilot은 기능을 commit하거나 push하거나 배포하지 않습니다. 유일한 commit은 새 프로젝트의 첫 뼈대입니다.
- **모든 agent가 같은 git 규칙을 따릅니다.** 변경을 합치는 방법과 릴리스 시점을 `RELEASE.md`에 한 번만 적으세요. 2factory를 설치하고 저장소를 clone한 사람도, [Soot](https://trysoot.com) 공장도 똑같이 일합니다. `bbs delivery init`이 대신 적어 줍니다. [설정할 수 있는 항목](.claude/skills/references/delivery-settings.md)
- **막히면 알려 줍니다.** 비밀번호, 브라우저, 테스트가 없으면 완료가 아니라 막힘으로 보고합니다.
- **사용 기록은 당신 컴퓨터에 남습니다.** 2factory의 실행 기록은 `~/.babysit/`에만 저장됩니다. 코드는 agent가 원래 쓰는 model 제공사로 전송됩니다.
- **간단한 질문이나 한 줄 수정**은 agent에게 바로 물어보세요. 2factory가 필요 없습니다.

## 2found의 다른 도구

| 다음 할 일 | 도구 |
|------------|------|
| 내 서버에 앱 올리기 | [**2server**](https://github.com/2found/2server) |
| 매일 하는 일을 작은 agent 팀에 맡기기 | [**Soot**](https://trysoot.com) |
| 고객이 제품을 찾게 하기 | [**2market**](https://2found.dev/#2market), 개발 중 |

## 문서(영어)

[설치와 문제 해결](docs/install.md) · [모든 명령](docs/skills.md) · [진행 상황 보기](docs/companion-cli.md) · [Team](docs/team.md) · [속도와 구조](docs/performance-and-architecture.md) · [설정](docs/operations.md) · [2found.dev의 전체 문서](https://2found.dev/docs/2build/)

coding agent는 [llms.txt](llms.txt)부터 읽으면 됩니다.

<details>
<summary>개발자용: 2factory의 구성</summary>

2factory는 두 부분입니다. **skills**는 agent가 따르는 작업 흐름이고, **`bbs`**는 계획, 진행 상황, 증거를 디스크에 저장하는 명령줄 도구입니다.

```bash
bbs dashboard                    # 브라우저에서 공장 보기
bbs update                       # 도구와 skills 업데이트
bbs autopilot snapshot --json    # 현재 ticket: 상태, 모드, 증거
bbs autopilot recover --json     # 위 내용에 재개용 발췌 추가
bbs team next <parent-ticket>    # 프로젝트에 다음으로 필요한 일
```

사용법은 `bbs <command> --help`, [bbs 참고 문서](docs/companion-cli.md), [git flow](.claude/skills/references/git-flow.md)를 보세요.

- `.claude/skills/`: skills와 작업 흐름 자료.
- `cmd/`, `internal/`: `bbs`의 Go 소스. hook(`bbs hooks <name>`)도 포함합니다. 빌드는 `go build -o bbs ./cmd/bbs`.
- `web/`: dashboard와 공장 UI([contract](docs/factory-ui.md)). 릴리스 빌드에 포함됩니다.
- `tests/`, `docs/`: 테스트와 문서.

작업 크기나 테스트 영향 같은 판단은 기록이 남는 명시적 단계입니다: [semantic-decision](.claude/skills/references/semantic-decision.md). 실행 기록은 `~/.babysit/analytics/`에 JSONL로 남습니다.

</details>

2factory의 예전 이름은 2build이고, 그 전에는 babysit이었습니다. `bbs` 명령, `bbs:` skills, `.babysit` 폴더, `2found/2build` 저장소, `2build` 플러그인은 이름을 그대로 두어 이전 설치도 계속 작동합니다. [브랜드와 이름](BRANDING.md)(영어)을 참고하세요.

## 라이선스

MIT. [LICENSE](LICENSE)를 참고하세요.
