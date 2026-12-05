# Documentation Template Instructions (Antigravity CLI)

このリポジトリは、プロジェクトの `docs/` 以下へ配置する設計文書テンプレートを管理する。
依頼を受けたら、まず対象のスケール（Small / Middle / Large）と、変更対象の文書責務を確認する。

## Antigravity CLI での運用方針

- このファイルはディレクトリベースの常時適用ルールとして機能するため、簡潔な指針のみを保ち、仕様や実装手順の詳細は書き込まず `<scale-dir>/specs/` や該当文書へ分離する。
- 作業開始時は `<scale-dir>/README.md` で構成を確認し、変更対象の文書責務に該当するファイルのみを読み込んで更新する。

## 文書の配置

- 要求は `<scale-dir>/requirements.md` に書く。
- ユースケースは `<scale-dir>/usecases.md` に書く。
- 構造・モジュール・連携は `<scale-dir>/architecture.md` に書く。
- 守るべき条件は `<scale-dir>/constraints.md` に書く。
- 実装に依存する詳細は `<scale-dir>/specs/` に書く。
- 重要な意思決定は `<scale-dir>/adr/` に ADR として書く。
- 実装詳細を親ディレクトリの `implementation.md` に戻さず、`specs/implementation.md` を更新する。

## 編集可能なファイル

プロジェクト固有の内容として、次のファイルは編集できる。

- `<scale-dir>/README.md`
- `<scale-dir>/requirements.md`
- `<scale-dir>/usecases.md`
- `<scale-dir>/architecture.md`
- `<scale-dir>/constraints.md`
- `<scale-dir>/specs/**/*.md`
- `<scale-dir>/adr/ADR_INDEX.md`
- `<scale-dir>/adr/ADR_NNNN_<short-title>.md`（新規 ADR）
- Middle の `<scale-dir>/domain-model.md`、`contracts.md`、`testing.md`
- Large の `<scale-dir>/domain-model.md`、`contracts.md`、`security.md`、`operations.md`、`testing.md`、`traceability.md`

## 編集禁止なファイル

利用プロジェクトでは、次のファイルをテンプレートの規約・入口として扱い、内容を直接変更しない。

- `AGENTS.md`
- `CLAUDE.md`
- `<scale-dir>/implementation.md`（`specs/` への入口。詳細を追加しない）
- `<scale-dir>/adr/README.md`
- `<scale-dir>/adr/ADR_RULES.md`
- `<scale-dir>/adr/ADR_TEMPLATE.md`
- `<scale-dir>/adr/ADR_INDEX.md` の列構成・ID形式

規約に不足がある場合は、先にテンプレートリポジトリの `ADR_RULES.md` と `ADR.md` を更新し、各スケールの `adr/ADR_RULES.md` へ反映する。プロジェクト固有の意思決定は ADR として追加する。

## ADR の扱い

- Decision には方針と適用範囲を書く。
- 実装手順、進捗、タスク表は ADR に書かず、`<scale-dir>/specs/` に書く。
- 事実の根拠は `References`、ADR 間の関係は `Related ADRs` に分ける。
- ADR の状態を変更したら `ADR_INDEX.md` も更新する。
- セキュリティ系 ADR は、脅威・対策・残余リスクを確認してから Accepted にする。

## 完了条件

文書変更を終える前に、次を確認する。

1. 内容が正しい文書責務に置かれている。
2. 実装詳細が `<scale-dir>/specs/` に集約されている。
3. ADR の追加・状態変更時は `ADR_INDEX.md` が更新されている。
4. 編集禁止ファイルを変更していない。
5. 参照リンクと見出しが壊れていない。
6. `docs-setup check` が利用できる環境では、必須ファイル・`ADR_INDEX.md` 整合性・`implementation.md` 行数に問題がない。
