<h1><picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/2factory-wordmark-dark.svg">
  <img src="assets/2factory-wordmark.svg" alt="2factory" width="272" height="60">
</picture></h1>

[English](README.md) | [Tiếng Việt](README.vi.md) | 中文 | [日本語](README.ja.md) | [한국어](README.ko.md)

![使用虚构 ticket 的 2factory 工厂：每个阶段是一个房间，每个运行中的会话是一个干活的毛球，旁边列出需要你处理的事项。](docs/assets/2factory-floor.png)

**coding agent 会写代码，2factory 让它把活干完。**

用一句话说出你要什么，点一点原型。agent 负责写代码、审查、修复并测试。你拿到的是能直接试用的结果，还附有检查记录。

**[用一个 prompt 开始](#安装) · [文档（英文）](https://2found.dev/docs/2build/) · [博客](https://2found.dev/blog/)**

开源（MIT）。支持 **Claude Code、Codex、Antigravity、OMP、Grok**，以及任何支持 Claude Code skills 的 coding agent。

## 你会省下什么

| 现在 | 用了 2factory |
|------|-------------|
| 一遍遍提醒 agent 去测试、审查、修复。 | 这些步骤 agent 自己走完。 |
| 代码写完才发现它理解错了。 | 先点原型，写代码之前就改对。 |
| “完成”只是 agent 的一句话。 | 完成时附上跑过的检查。哪一项没能跑，会说明是哪项、为什么。 |
| 重启之后就断了线。 | 计划和进度都已保存，从停下的地方继续。 |

<a id="安装"></a>

## 用一个 prompt 开始

把这段粘贴到你的 coding agent：

```text
为我正在使用的 coding agent 安装 2factory，按照
https://raw.githubusercontent.com/2found/2build/main/docs/install.md 操作。
确认 bbs 命令和 skills 都能用。缺少什么就直接告诉我缺什么，不要说已经装好。
然后告诉我是否需要重启，以及第一个任务该输入什么。
```

继续用你现有的 agent 和套餐，2factory 不需要单独的账户。agent 的正常使用费用照常计算。

<details>
<summary>想自己运行命令？</summary>

macOS 或 Linux，使用 Homebrew：

```bash
brew tap 2found/2build https://github.com/2found/2build
brew install 2found/2build/bbs
bbs install
```

装完后重启 agent。[Grok 和其他 agent](docs/install.md#grok-and-other-compatible-agents)、[没有 Homebrew](docs/install.md#release-archives-macos-or-linux) 以及 Windows（通过 WSL）请看[安装指南](docs/install.md)（英文）。

</details>

<a id="autopilot单个-ticket"></a>

## 第一个任务

在 agent 中打开你的项目，用自己的话说出想要什么：

```text
/bbs:autopilot "让客户保存一次搜索，下次可以直接再用"
```

1. **你先看到效果。** agent 给出计划；涉及界面时，还有一个可以点击的原型。小界面的目标是大约五分钟，实际取决于任务和 model。
2. **你同意，或说出要改什么。** 没有你的同意就不会开始构建。
3. **剩下的它来做。** 写代码、审查、修复、测试。
4. **你试用结果。** 改动留在项目里，尚未 commit，要不要由你决定。不会 push，也不会上线。

第一次建议选一个小任务，项目里最好已有测试，或有别的方法检查结果。

<details>
<summary>Codex、OMP 和其他 agent</summary>

| Agent | 输入 |
|-------|------|
| Claude Code、Grok | `/bbs:autopilot "…"` |
| Codex | `$bbs:autopilot "…"` |
| OMP | `/autopilot "…"` |
| Antigravity 和其他 | 请它为你的任务使用已安装的 `autopilot` skill |

常用选项：`--stop-after=plan` 在计划完成后停下。`--auto` 不提问：agent 自己批准计划，一直做到完成或被阻塞。重启后，把它最后一条消息里的 ticket ID 给它即可继续。

</details>

## 看看工厂在做什么

```bash
bbs dashboard
```

首页是一张工厂剖面图。流程里的每个阶段是一个房间，每个正在运行的 agent 会话是一个干活的毛球，每个 ticket 是一个包裹。需要你处理的事项排在最前面。保存的状态没有变化，画面就不会动；`bbs` 不知道的内容会显示为未知。

- **自定义阶段。** 在 `.babysit/factory/` 中写明角色、阶段和需要问人的地方，再运行 `bbs factory check`。这些文件改变的是工厂图，不改变 agent 的做法。
- **交付节奏。** `bbs factory flow` 比较最近 7 天与之前 7 天：进入主分支的改动数、从第一次 commit 到合入的时间、修复类改动的占比。
- **定期保养。** `bbs factory upkeep on` 让 agent 每周修掉一个代价高的问题。默认关闭。agent 独自工作，不会请求授权，修改保持未 commit，等你查看。

[Factory 文件、flow 与 upkeep](docs/factory.md)（英文）

## 只有一个想法？

打开一个空文件夹，输入想法。没有想法就留空，agent 会先了解你，再给出三个建议。

```text
/bbs:autopilot "我的瑜伽馆预约页面"
```

最多回答三个问题，就能得到可点击的原型。之后只输入 `/bbs:autopilot`，它总会做下一步：

1. **给真实的人看。** agent 准备一个带原型的页面、两篇帖子和一条短视频命令。页面经你同意才上线，帖子由你自己发。
2. **听他们怎么说。** 把数据和评论带回来，agent 对照发布前定好的目标，建议构建、修改或停止。
3. **正式构建。** agent 用经过测试的 [starter](docs/starters.md) 搭好产品，之后每运行一次就增加一个功能。
4. **上线。** 运行 `/bbs:release`。它会先说明要创建什么、花多少钱。

赶时间的话，看完原型就可以直接构建。

## 今天需要什么？

| 你想 | 输入 |
|------|------|
| 增加功能或修 bug | `/bbs:autopilot "<你想要的>"` |
| 构建前先试一个界面 | `/bbs:design-ui "<界面>"` |
| 弄清应用为什么慢 | `/bbs:perf-audit` |
| 清掉代码里一个代价高的问题 | `/bbs:autopilot upkeep` |
| 上线 | `/bbs:release` |
| 做一条营销短视频 | `/bbs:marketing-video "<目标>"` |
| 交出整个项目 | `/bbs:team "<项目>"` |

[全部命令](docs/skills.md)（英文）

一个真实案例：2found 自己的产品 2novel 在一次大批量取消后卡住了约四分钟。`/bbs:perf-audit` 查到问题出在退款代码，而应用本身只用了约 1% 的单核 CPU。修复后卡顿降到约 15 秒，没有换更大的服务器，复测还找到了下一个原因。[阅读案例](docs/performance-and-architecture.md#a-real-case)（英文）

<a id="配置-foreman"></a>
<a id="foreman多-ticket-项目"></a>
<a id="team"></a>

## 交出整个项目

`/bbs:team` 就像你雇的一支产品团队，你只和它碰面两次：

1. **开始时**，你确认要做什么，并批准带有完整产品原型的设计。
2. **结束时**，你试用成品，然后同意发布，或说出要改什么。

中间它分阶段设计、构建、审查和测试，几乎不需要你。它比 Autopilot 花费更多，并且需要 [Orca](https://www.onorca.dev)，所以先从 Autopilot 开始，等你想放手一个大项目时再用 Team。[Team 如何工作](docs/team.md)（英文）

## 先了解这些

- **决定权在你。** Autopilot 不会替你 commit 功能、push 或部署。它唯一的 commit 是全新项目的骨架。
- **每个 agent 都遵守同一套 git 规则。** 在 `RELEASE.md` 里写一次：改动怎么合并，什么时候发布。装了 2factory 并 clone 这个仓库的人，以及 [Soot](https://trysoot.com) 工厂，都会照同样的方式工作。`bbs delivery init` 可以替你写好。[可以设置的项目](.claude/skills/references/delivery-settings.md)
- **卡住了会告诉你。** 缺少密码、浏览器或测试时，会报告为阻塞，不算完成。
- **使用记录留在你的电脑上。** 2factory 只在本机 `~/.babysit/` 下记录运行历史。你的代码会发送给 agent 本来就在使用的 model 提供商。
- **简单提问或改一行代码**，直接问 agent 就行，用不着 2factory。

## 2found 的其他工具

| 下一步 | 工具 |
|--------|------|
| 把应用部署到你自己的服务器 | [**2server**](https://github.com/2found/2server) |
| 把日常工作交给一支小型 agent 团队 | [**Soot**](https://trysoot.com) |
| 让客户找到你的产品 | [**2market**](https://2found.dev/#2market)，开发中 |

## 文档（英文）

[安装与排错](docs/install.md) · [全部命令](docs/skills.md) · [查看进度](docs/companion-cli.md) · [Team](docs/team.md) · [速度与架构](docs/performance-and-architecture.md) · [设置](docs/operations.md) · [2found.dev 上的全部文档](https://2found.dev/docs/2build/)

coding agent 可以从 [llms.txt](llms.txt) 开始读。

<details>
<summary>给开发者：2factory 的组成</summary>

2factory 有两部分：**skills** 是 agent 遵循的工作流；**`bbs`** 是配套命令行工具，把计划、进度和证据保存在磁盘上。

```bash
bbs dashboard                    # 在浏览器中查看工厂
bbs update                       # 更新工具和 skills
bbs autopilot snapshot --json    # 当前 ticket：状态、模式和证据
bbs autopilot recover --json     # 同上，并附上继续工作所需的摘录
bbs team next <parent-ticket>    # 项目下一步需要什么
```

运行 `bbs <command> --help` 查看用法，或阅读 [bbs 参考](docs/companion-cli.md)和 [git flow](.claude/skills/references/git-flow.md)。

- `.claude/skills/`：skills 和工作流参考。
- `cmd/`、`internal/`：`bbs` 的 Go 源码，包括 hook（`bbs hooks <name>`）。用 `go build -o bbs ./cmd/bbs` 构建。
- `web/`：dashboard 和工厂界面（[contract](docs/factory-ui.md)），已内嵌在发布版本中。
- `tests/`、`docs/`：测试和文档。

任务大小、测试影响等判断都是明确且有记录的步骤，见 [semantic-decision](.claude/skills/references/semantic-decision.md)。运行记录以 JSONL 保存在 `~/.babysit/analytics/`。

</details>

2factory 以前叫 2build，更早叫 babysit。`bbs` 命令、`bbs:` skills、`.babysit` 文件夹、`2found/2build` 仓库和 `2build` 插件保留原名，旧的安装可以继续使用。见[品牌与命名](BRANDING.md)（英文）。

## 许可证

MIT，见 [LICENSE](LICENSE)。
