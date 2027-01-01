<h1><picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/2factory-wordmark-dark.svg">
  <img src="assets/2factory-wordmark.svg" alt="2factory" width="272" height="60">
</picture></h1>

[English](README.md) | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | 日本語 | [한국어](README.ko.md)

![架空の ticket を載せた 2factory の工場。各ステージが部屋、動いているセッションが働く毛玉で、対応が必要な項目が一覧になっています。](docs/assets/2factory-floor.png)

**コードを書くのは coding agent。最後まで仕上げさせるのが 2factory。**

ほしいものを一文で伝え、プロトタイプを触って確かめます。agent がコードを書き、レビューし、直し、テストします。手元に届くのは、すぐ試せる成果と、何を確認したかの記録です。

**[1 つの prompt で始める](#インストール) · [ドキュメント（英語）](https://2found.dev/docs/2build/) · [ブログ](https://2found.dev/blog/)**

オープンソース（MIT）。**Claude Code、Codex、Antigravity、OMP、Grok** と、Claude Code skills に対応する coding agent で使えます。

## 何が変わるか

| いま | 2factory があると |
|------|-----------------|
| テスト、レビュー、修正を agent に何度も指示する。 | agent が自分でそこまで進める。 |
| コードができてから、意図の取り違えに気づく。 | 先にプロトタイプを触り、書く前に直せる。 |
| 「完了」は agent の自己申告。 | 実行した確認が付いてくる。できなかった確認は、どれがなぜかを伝える。 |
| 再起動すると流れが途切れる。 | 計画と進み具合が残っていて、止まったところから続けられる。 |

<a id="インストール"></a>

## 1 つの prompt で始める

coding agent に次を貼り付けてください：

```text
今使っている coding agent に 2factory をインストールしてください。手順は
https://raw.githubusercontent.com/2found/2build/main/docs/install.md に従ってください。
bbs コマンドと skills の両方が動くことを確認し、足りないものがあれば、
成功したことにせず何が足りないかを教えてください。
そのあと、再起動が必要かどうかと、最初のタスクで入力する内容を正確に教えてください。
```

いま使っている agent とプランをそのまま使います。2factory 用のアカウントは不要です。agent の通常の利用料金はかかります。

<details>
<summary>自分でコマンドを実行する場合</summary>

macOS / Linux で Homebrew を使う場合：

```bash
brew tap 2found/2build https://github.com/2found/2build
brew install 2found/2build/bbs
bbs install
```

終わったら agent を再起動してください。[Grok などほかの agent](docs/install.md#grok-and-other-compatible-agents)、[Homebrew がない場合](docs/install.md#release-archives-macos-or-linux)、Windows（WSL 経由）は[インストールガイド](docs/install.md)（英語）にあります。

</details>

<a id="autopilot1-つの-ticket"></a>

## 最初のタスク

agent でプロジェクトを開き、ほしいものを自分の言葉で入力します：

```text
/bbs:autopilot "お客さまが検索条件を保存して、あとでもう一度使えるようにする"
```

1. **まず見られます。** agent が計画を示し、画面のある作業ならクリックできるプロトタイプも出します。小さな画面なら 5 分ほどが目標ですが、タスクとモデルで変わります。
2. **承認するか、直したい点を伝えます。** 承認するまで作り始めません。
3. **残りは agent が進めます。** コードを書き、レビューし、直し、テストします。
4. **結果を試します。** 変更はプロジェクトの中にあり、まだ commit されていません。残すかどうかはあなたが決めます。push も公開もされません。

最初は、テストなど結果を確かめる手段があるプロジェクトで、小さなタスクを選んでください。

<details>
<summary>Codex、OMP、そのほかの agent</summary>

| Agent | 入力 |
|-------|------|
| Claude Code、Grok | `/bbs:autopilot "…"` |
| Codex | `$bbs:autopilot "…"` |
| OMP | `/autopilot "…"` |
| Antigravity など | インストール済みの `autopilot` skill をそのタスクに使うよう頼む |

よく使うオプション：`--stop-after=plan` は計画ができたところで止まります。`--auto` は質問をせず、agent が自分で計画を承認し、完了するか行き詰まるまで進めます。再起動したら、最後のメッセージにある ticket ID を渡すと続きから始まります。

</details>

## 工場の様子を見る

```bash
bbs dashboard
```

最初のページは工場の断面図です。ワークフローの各ステージが部屋、動いている agent セッションが働く毛玉、ticket が荷物です。あなたの対応が必要な項目が最初に並びます。保存された状態が変わらなければ何も動かず、`bbs` にわからないことは「不明」と表示されます。

- **独自のステージ。** `.babysit/factory/` に役割、ステージ、人に確認する箇所を書いて、`bbs factory check` で検査します。このファイルで変わるのは工場の描き方で、agent の動き方は変わりません。
- **流れの数字。** `bbs factory flow` は直近 7 日間とその前の 7 日間を比べます。ベースブランチに入った変更の数、最初の commit から取り込みまでの時間、修正の割合です。
- **定期保守。** `bbs factory upkeep on` にすると、agent が週に一度、高くつく問題を 1 つ直します。初期状態はオフです。agent は許可を求めずに単独で作業し、修正は commit せずに残します。

[Factory ファイル、flow、upkeep](docs/factory.md)（英語）

## まだアイデアだけ？

空のフォルダを開いてアイデアを入力します。なければ空欄のままで構いません。agent があなたのことを尋ね、3 つ提案します。

```text
/bbs:autopilot "ヨガスタジオの予約ページ"
```

質問は多くて 3 つ。答えるとクリックできるプロトタイプができます。そのあとは `/bbs:autopilot` とだけ入力すれば、いつも次の一歩を進めます：

1. **人に見せる。** プロトタイプを載せたページ、投稿 2 本、短い動画用のコマンドを用意します。ページの公開はあなたの承認後、投稿するのはあなたです。
2. **反応から学ぶ。** 数字とコメントを渡すと、投稿前に決めた目標と比べて、作る・直す・やめるのどれかを勧めます。
3. **本物を作る。** テスト済みの [starter](docs/starters.md) から製品を立ち上げ、以後は実行するたびに機能を 1 つ加えます。
4. **公開する。** `/bbs:release` を実行します。何を作り、いくらかかるかを先に伝えます。

急ぐときは、プロトタイプのあとすぐに作り始めることもできます。

## 今日は何をしますか

| やりたいこと | 入力 |
|--------------|------|
| 機能を足す、バグを直す | `/bbs:autopilot "<ほしいもの>"` |
| 作る前に画面を試す | `/bbs:design-ui "<画面>"` |
| アプリが遅い理由を知る | `/bbs:perf-audit` |
| コードの中の高くつく問題を 1 つ片付ける | `/bbs:autopilot upkeep` |
| 公開する | `/bbs:release` |
| 短い宣伝動画を作る | `/bbs:marketing-video "<目的>"` |
| プロジェクトを丸ごと任せる | `/bbs:team "<プロジェクト>"` |

[すべてのコマンド](docs/skills.md)（英語）

実際の例：2found の製品 2novel は、大量のキャンセルのあと約 4 分間固まりました。`/bbs:perf-audit` が突き止めた原因は返金処理のコードで、アプリ自体が使っていた CPU は 1 コアの約 1% でした。修正後は約 15 秒まで縮まり、サーバーは大きくしていません。再測定で次の原因も見つかりました。[事例を読む](docs/performance-and-architecture.md#a-real-case)（英語）

<a id="foreman-の設定"></a>
<a id="foreman複数-ticket-のプロジェクト"></a>
<a id="team"></a>

## プロジェクトを丸ごと任せる

`/bbs:team` は、雇ったプロダクトチームのように動きます。会うのは 2 回だけです：

1. **はじめに**、何を作るかを確認し、製品全体のプロトタイプが付いた設計を承認します。
2. **おわりに**、できあがった製品を試し、公開を認めるか、直したい点を伝えます。

その間は、チームが段階ごとに設計、開発、レビュー、テストを進め、あなたの手はほとんど要りません。Autopilot より費用がかかり、[Orca](https://www.onorca.dev) が必要です。まず Autopilot で始め、大きなプロジェクトから手を離したくなったら Team に移ってください。[Team の仕組み](docs/team.md)（英語）

## 知っておいてほしいこと

- **決めるのはあなたです。** Autopilot は機能の commit も push もデプロイもしません。唯一の commit は、まっさらなプロジェクトの骨組みです。
- **どの agent も同じ git のルールで動きます。** 変更の取り込み方とリリースの時期を `RELEASE.md` に一度書くだけです。2factory を入れてリポジトリを clone した人も、[Soot](https://trysoot.com) の工場も、同じやり方で作業します。`bbs delivery init` で書き込めます。[設定できる項目](.claude/skills/references/delivery-settings.md)
- **行き詰まったら伝えます。** パスワード、ブラウザ、テストが足りないときは、完了ではなくブロックとして報告します。
- **利用記録は手元に残ります。** 2factory の実行記録は、あなたのパソコンの `~/.babysit/` にだけ保存されます。コードは、agent がもともと使っているモデル提供元に送られます。
- **ちょっとした質問や 1 行の修正**なら、agent に直接頼めば十分です。

## 2found のほかのツール

| 次にすること | ツール |
|--------------|--------|
| 自分のサーバーにアプリを載せる | [**2server**](https://github.com/2found/2server) |
| 日々の仕事を小さな agent チームに任せる | [**Soot**](https://trysoot.com) |
| お客さまに製品を見つけてもらう | [**2market**](https://2found.dev/#2market)（開発中） |

## ドキュメント（英語）

[インストールと困ったとき](docs/install.md) · [すべてのコマンド](docs/skills.md) · [進み具合を見る](docs/companion-cli.md) · [Team](docs/team.md) · [速度と構成](docs/performance-and-architecture.md) · [設定](docs/operations.md) · [2found.dev の全ドキュメント](https://2found.dev/docs/2build/)

coding agent は [llms.txt](llms.txt) から読み始められます。

<details>
<summary>開発者向け：2factory の構成</summary>

2factory は 2 つの部分からなります。**skills** は agent が従うワークフロー、**`bbs`** は計画、進み具合、証拠をディスクに残すコマンドラインツールです。

```bash
bbs dashboard                    # ブラウザで工場を見る
bbs update                       # ツールと skills を更新する
bbs autopilot snapshot --json    # 現在の ticket：状態、モード、証拠
bbs autopilot recover --json     # 上に加えて、再開用の抜粋
bbs team next <parent-ticket>    # プロジェクトに次に必要なこと
```

使い方は `bbs <command> --help`、または [bbs リファレンス](docs/companion-cli.md)と [git flow](.claude/skills/references/git-flow.md) を参照してください。

- `.claude/skills/`：skills とワークフローの資料。
- `cmd/`、`internal/`：`bbs` の Go ソース。hook（`bbs hooks <name>`）も含みます。ビルドは `go build -o bbs ./cmd/bbs`。
- `web/`：dashboard と工場の UI（[contract](docs/factory-ui.md)）。リリース版に組み込まれています。
- `tests/`、`docs/`：テストとドキュメント。

タスクの大きさやテストへの影響といった判断は、記録に残る明示的なステップです：[semantic-decision](.claude/skills/references/semantic-decision.md)。実行記録は JSONL で `~/.babysit/analytics/` に残ります。

</details>

2factory の旧名は 2build、その前は babysit です。`bbs` コマンド、`bbs:` skills、`.babysit` フォルダ、`2found/2build` リポジトリ、`2build` プラグインは名前を変えていないので、以前の環境もそのまま動きます。[ブランドと命名](BRANDING.md)（英語）を参照してください。

## ライセンス

MIT。[LICENSE](LICENSE) を参照してください。
