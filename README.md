# ticket-price-modeling (Go version)

Go言語での映画チケット料金決定ドメインモデル

TypeScriptで実装した [ticket-price-modeling](https://github.com/yasukekuroda/ticket-price-modeling) をGo言語で移植しました。

## お題

https://cinemacity.co.jp/ticket/

この料金表に基づいて映画料金を決定するドメインモデルを作る。
料金表は 2023年7月21日改訂 のものを参照した。

## 考慮しないもの

- 同伴者
- ※特別興行の場合は上記の限りではございません。
- ※【極上爆音上映】はレイトショー割適用外です。
- ※パーク 80 の割引は終了しました。すでに券をお持ちの方は有効期限までお使いいただけます。

## Prerequisites

Go 1.26 以上

## Getting Started

```bash
$ cd study__ticket-price-modeling-go
$ go mod tidy
```

## Usage

現在日時を元に最適なプランを選択して表示する

```bash
$ go run ./src/main.go
```

テストを実行する

```bash
$ go test ./src/...
```

詳細なテスト出力を表示

```bash
$ go test ./src/... -v
```

## 注意点

- 祝日には対応していない
- テストケースは網羅的ではない
- 複数のプランで同一料金になる場合にどちらのプランが選択されるかは考慮していない

## ファイル構成

```
src/
├── main.go
├── cli/
│   └── ask_questions.go（ユーザー入力）
├── domain/
│   ├── calculator/
│   │   ├── best_plan_calculator.go
│   │   └── best_plan_calculator_test.go
│   ├── customer/（顧客情報）
│   │   ├── age.go
│   │   ├── age_test.go
│   │   ├── customer.go
│   │   ├── customer_test.go
│   │   └── category/
│   │       ├── cinema_citizen_category.go
│   │       ├── disability_category.go
│   │       └── school_category.go
│   ├── date/（日付）
│   │   ├── cinema_date.go
│   │   └── cinemaDate_test.go
│   ├── plan/（プラン）
│   │   ├── core/
│   │   │   ├── plan.go
│   │   │   ├── plans.go
│   │   │   └── plans_test.go
│   │   └── implementation/
│   │       ├── general_plan.go
│   │       ├── general_plan_test.go
│   │       ├── senior_plan.go
│   │       ├── cinema_citizen_plan.go
│   │       ├── cinema_citizen_senior_plan.go
│   │       ├── high_school_student_plan.go
│   │       ├── university_student_plan.go
│   │       ├── infant_and_elementary_school_student_plan.go
│   │       ├── disability_plan.go
│   │       └── disability_under_high_school_student_plan.go
│   └── pricing/（価格計算）
│       ├── price.go
│       └── (best_plan_calculator は domain/calculator に統合済み)
```
