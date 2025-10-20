# notifyctl

リモートサーバーでの長時間実行タスク(機械学習の学習など)の完了を、SlackやTeamsに通知するCLIツールです。

## 概要

`notifyctl`は、`nohup`などでバックグラウンド実行したタスクの完了を、SlackやMicrosoft Teamsに通知するためのシンプルなコマンドラインツールです。実験サーバーで学習を回したときに、完了通知をスマートフォンで受け取ることができます。

## 特徴

- **複数の通知先に対応**: Slack、Microsoft Teams
- **柔軟な設定**: コマンドライン引数、環境変数、`.env`ファイルで設定可能
- **リトライ機能**: ネットワークエラー時の自動リトライ
- **タイムアウト設定**: HTTPリクエストのタイムアウト制御
- **ジョブ情報の通知**: ジョブID、終了コード、ホスト名、実行時刻などを通知

## インストール

```bash
make build
```

ビルドされたバイナリは `bin/notifyctl` に生成されます。

## 使い方

### 基本的な使い方

```bash
# Slackに通知
./bin/notifyctl --dest slack --job my-training-job --code 0

# Teamsに通知
./bin/notifyctl --dest teams --job my-training-job --code 0
```

### 機械学習タスクでの使用例（Slack Bot を使用）

```bash
# 学習スクリプトの実行と完了通知
nohup bash -c 'python train.py; code=$?; ./bin/notifyctl --dest slack --job "exp-42" --code $code --note "ResNet50 training completed"' &
```
#### Slack Bot
![alt text](./assets/image.png)

### 環境変数での設定

`.env`ファイルを作成して、Webhook URLを設定できます:

```bash
cp .env.example .env
# .envファイルを編集
```

`.env`:
```
SLACK_WEBHOOK="https://hooks.slack.com/services/YOUR/WEBHOOK/URL"
TEAMS_WEBHOOK="https://outlook.office.com/webhook/YOUR/WEBHOOK/URL"
```

### コマンドラインオプション

```bash
./bin/notifyctl [options]

Required:
  --job string           ジョブID (必須)
  --slack-webhook string Slack Webhook URL (環境変数: SLACK_WEBHOOK)
  --teams-webhook string Teams Webhook URL (環境変数: TEAMS_WEBHOOK)

Options:
  --dest string          通知先: slack|teams (default "slack")
  --code int             終了コード (default 0)
  --note string          追加メモ (任意)
  --host string          ホスト名の上書き (任意、デフォルトは自動取得)
  --timeout duration     HTTPリクエストのタイムアウト (default 5s)
  --retries int          失敗時のリトライ回数 (default 3)
  --backoff duration     初期バックオフ時間 (default 1s)
```

## 設定方法

Webhook URLは以下のいずれかの方法で設定します:

1. コマンドライン引数 (`--slack-webhook`, `--teams-webhook`)
2. 環境変数 (`SLACK_WEBHOOK`, `TEAMS_WEBHOOK`)
3. `.env`ファイル

### Slack Webhook URLの取得

1. Slackワークスペースの管理画面から「Incoming Webhooks」アプリを追加
2. 通知先チャンネルを選択
3. 生成されたWebhook URLをコピー

### Teams Webhook URLの取得

1. Teamsのチャンネルで「コネクタ」を選択
2. 「Incoming Webhook」を追加
3. 名前を設定し、Webhook URLをコピー

## 開発

### 必要な環境

- Go 1.21以上

### ビルド

```bash
make build
```

### テスト実行

```bash
# Slackへのテスト通知
make run-slack

# Teamsへのテスト通知
make run-teams
```

## プロジェクト構成

```
notifyctl/
├── cmd/
│   └── notifyctl/
│       └── main.go              # エントリーポイント
├── internal/
│   ├── notifier/
│   │   ├── notifier.go          # 通知ロジックの本体
│   │   └── message.go           # メッセージ構造体
│   ├── driver/
│   │   ├── driver.go            # ドライバインターフェース
│   │   ├── slack/
│   │   │   └── slack.go         # Slack通知ドライバ
│   │   └── teams/
│   │       └── teams.go         # Teams通知ドライバ
│   ├── httpx/
│   │   └── client.go            # HTTPクライアント(リトライ機能付き)
│   └── util/
│       └── env.go               # 環境変数ユーティリティ
├── pkg/
│   └── version/
│       └── version.go           # バージョン情報
├── configs/                     # 設定ファイル
├── bin/                         # ビルド成果物
│   └── notifyctl
├── .env.example                 # 環境変数のサンプル
├── go.mod
├── Makefile
└── README.md
```

## ライセンス

MIT