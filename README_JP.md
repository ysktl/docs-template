# Project Documentation Templates

> [English](README.md) | 日本語

プロジェクトの規模に応じた設計・要求整理ドキュメントのテンプレート集です。
選択したスケールのディレクトリを、対象リポジトリの `docs/` 以下へコピーして使用します。

## 使い方

### 1. 対話式セットアップ TUI を使う（推奨）

`CLAUDE.md` や `AGENTS.md`（Antigravity CLI 用）だけでは補完しにくいスケール判定・初期値入力・`CLAUDE.md` / `AGENTS.md` の安全追記・既存ファイルの競合回避を、順番かつ対話的に実行できます（テンプレートはバイナリに埋め込まれているため、任意のリポジトリから実行可能です）。

```bash
# インストールまたは直接実行
go run ./cmd/docs-setup --target /path/to/your-repo

# 変更せずにプランのみ確認（Dry-Run）
go run ./cmd/docs-setup --target /path/to/your-repo --dry-run

# 既存 docs/ の健全性・ADR_INDEX 整合性・残存 TODO を診断
go run ./cmd/docs-setup check --target /path/to/your-repo
```

### 2. 手動でコピーして使う

1. [SCALE_GUIDE.md](SCALE_GUIDE.md) でプロジェクトのスケールを選ぶ。
2. `small/`、`middle/`、`large/` のいずれかを対象リポジトリの `docs/` にコピーする。
3. 各ファイルの `<!-- TODO -->` を埋める。
4. `docs/adr/` に ADR を追加し、[ADR_RULES.md](ADR_RULES.md) に従って一覧を更新する。

コピー後の構成例:

```text
<repository>/docs/
├── README.md
├── requirements.md
├── usecases.md
├── architecture.md
├── constraints.md
├── implementation.md
├── specs/
│   ├── README.md
│   └── implementation.md
└── adr/
    ├── README.md
    ├── ADR_RULES.md
    ├── ADR_INDEX.md
    └── ADR_TEMPLATE.md
```

テンプレート内の `README.md` は、対象プロジェクトのドキュメントの読み方と更新方針を記録するファイルです。

## 文書の責務

| 文書 | 書くこと | 書かないこと |
| --- | --- | --- |
| Requirements | 何が必要か、受入条件は何か | 実装手順・採用技術の詳細 |
| Use cases | 誰が、どの条件で、何をするか | クラス設計・DB設計 |
| Architecture | システムをどう分割し、どう連携させるか | 作業タスク・進捗 |
| Constraints | 守るべき制約、非機能条件、例外 | 制約を満たす具体的な作業手順 |
| Implementation | 実装上の詳細、構成、手順、検証 | 意思決定の理由そのもの（ADRへ記録） |
| ADR | 重要な意思決定とその理由 | 移行計画、進捗、タスク表 |

## ADR

ADR の共通規約は [ADR_RULES.md](ADR_RULES.md)、基本形は [ADR.md](ADR.md) を参照します。
各スケールには、コピー後に自己完結するよう `adr/` 配下の運用用ファイルも含めています。
