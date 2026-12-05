# Scale Guide

テンプレートは、チーム人数ではなく「変更の影響範囲」「外部との接点」「運用上の失敗コスト」で選びます。
迷う場合は小さい方から始め、ドキュメントの不足が明らかになった時点で上位スケールへ移行します。

| Scale | 目安 | 含まれる文書 |
| --- | --- | --- |
| Small | 単一サービス・小さなチーム・外部連携が少ない | README, Requirements, Use cases, Architecture, Constraints, Implementation, ADR |
| Middle | 複数モジュール・複数担当者・外部サービスや永続化がある | Small + Domain model, API/Data contracts, Testing |
| Large | 複数実行環境・高い可用性/安全性要求・複数チーム | Middle + Security, Operations, Traceability |

## 変更の考え方

- Small は、1 ファイルに集約できる内容を無理に分割しない。
- Middle は、担当範囲や契約が分かれるところを明示する。
- Large は、障害・セキュリティ・変更の追跡に必要な情報を独立した文書にする。
- どのスケールでも、制約と実装詳細は別ファイルにする。
