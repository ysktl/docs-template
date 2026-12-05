# Architecture

## 1. 全体構成

```mermaid
flowchart TB
  Users --> Edge
  Edge --> Services
  Services --> Data
  Services --> ExternalSystems
  Services --> Observability
```

<!-- TODO: 実際の構成、信頼境界、データ所在を追記する。 -->

## 2. モジュール・チーム・所有権

| モジュール | 責務 | Interface/契約 | Owner | 変更の影響範囲 |
| --- | --- | --- | --- | --- |
| <!-- TODO --> | <!-- TODO --> | <!-- TODO --> | <!-- TODO --> | <!-- TODO --> |

## 3. 実行時の流れと障害分離

<!-- TODO: 同期/非同期、タイムアウト、隔離、復旧の境界を記載する。 -->

## 4. 設計判断

- <!-- TODO: ADR番号とタイトル -->
