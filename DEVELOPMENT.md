# 開発ガイド

## 目次
- [Docker コマンド](#docker-コマンド)
- [API テスト](#api-テスト)
- [コンテナ内JSONファイル操作](#コンテナ内jsonファイル操作)
- [デバッグ](#デバッグ)

---

## Docker コマンド

### コンテナの起動・停止

```bash
# コンテナ起動
docker-compose up

# バックグラウンドで起動
docker-compose up -d

# 再ビルドして起動
docker-compose up --build

# コンテナ停止
docker-compose down

# 特定のコンテナを再起動
docker restart task-control-backend
docker restart task-control-frontend
```

### コンテナの状態確認

```bash
# 起動中のコンテナ一覧
docker ps

# task-control関連のコンテナのみ表示
docker ps --filter "name=task-control"

# コンテナのログ確認
docker logs task-control-backend
docker logs task-control-frontend

# ログをリアルタイムで追跡
docker logs -f task-control-backend

# 最新30行のログを表示
docker logs task-control-backend --tail 30
```

---

## API テスト

### ヘルスチェック

```bash
curl http://localhost:8080/health
```

### タスク管理API

#### 1. タスク一覧取得
```bash
# 基本
curl http://localhost:8080/api/tasks

# jqで整形
curl http://localhost:8080/api/tasks | jq .
```

#### 2. タスク作成
```bash
# 基本的なタスク作成
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "プロジェクト企画書作成",
    "description": "市場調査を含む企画書を作成する",
    "priority": 3
  }' | jq .

# 期限付きタスク作成
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "週次レポート作成",
    "description": "進捗状況をまとめる",
    "priority": 2,
    "due_date": "2025-01-20T17:00:00Z"
  }' | jq .

# シンプル（1行）
curl -X POST http://localhost:8080/api/tasks -H "Content-Type: application/json" -d '{"title":"テストタスク","description":"説明","priority":1}' | jq .
```

#### 3. 特定タスク取得
```bash
# IDを指定して取得
curl http://localhost:8080/api/tasks/{task-id} | jq .

# 例
curl http://localhost:8080/api/tasks/some-unique-id | jq .
```

#### 4. タスク更新
```bash
curl -X PUT http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "id": "some-unique-id",
    "title": "更新後のタイトル",
    "description": "更新された説明",
    "priority": 2,
    "status": 1
  }' | jq .

# ステータス更新（完了に変更）
curl -X PUT http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "id": "some-unique-id",
    "title": "既存タイトル",
    "description": "既存説明",
    "priority": 1,
    "status": 1
  }' | jq .
```

#### 5. タスク削除
```bash
curl -X DELETE http://localhost:8080/api/tasks/{task-id}

# 例
curl -X DELETE http://localhost:8080/api/tasks/some-unique-id
```

---

## コンテナ内JSONファイル操作

### 基本操作

#### ファイル内容を表示

```bash
# 整形なし
docker exec task-control-backend cat /app/data/tasks.json

# jqで整形
docker exec task-control-backend cat /app/data/tasks.json | jq .
```

#### ローカルにコピー

```bash
# カレントディレクトリにコピー
docker cp task-control-backend:/app/data/tasks.json ./tasks.json

# 特定のパスにコピー
docker cp task-control-backend:/app/data/tasks.json ./backend/data/tasks.json
```

#### ファイルをコンテナにコピー（逆方向）

```bash
# ローカルのファイルをコンテナにコピー
docker cp ./tasks.json task-control-backend:/app/data/tasks.json
```

### データ確認・分析

```bash
# タスク数を確認
docker exec task-control-backend cat /app/data/tasks.json | jq '. | length'

# 最新のタスクのみ表示
docker exec task-control-backend cat /app/data/tasks.json | jq '.[-1]'

# 最初のタスクのみ表示
docker exec task-control-backend cat /app/data/tasks.json | jq '.[0]'

# タイトル一覧を表示
docker exec task-control-backend cat /app/data/tasks.json | jq '.[].title'

# 特定IDのタスクを検索
docker exec task-control-backend cat /app/data/tasks.json | jq '.[] | select(.id=="some-unique-id")'

# 優先度が3のタスクのみ表示
docker exec task-control-backend cat /app/data/tasks.json | jq '.[] | select(.priority==3)'

# 完了済みタスクのみ表示（status=1）
docker exec task-control-backend cat /app/data/tasks.json | jq '.[] | select(.status==1)'
```

### リアルタイム監視

```bash
# 1秒ごとにJSONファイルの内容を更新表示
watch -n 1 "docker exec task-control-backend cat /app/data/tasks.json | jq ."

# タスク数の変化を監視
watch -n 1 "docker exec task-control-backend cat /app/data/tasks.json | jq '. | length'"
```

### データのリセット

```bash
# 空配列で初期化
docker exec task-control-backend sh -c 'echo "[]" > /app/data/tasks.json'

# 確認
docker exec task-control-backend cat /app/data/tasks.json | jq .
```

---

## デバッグ

### バックエンドのデバッグ

```bash
# コンテナ内のファイル構造確認
docker exec task-control-backend ls -la /app/

# ディレクトリ構造を確認
docker exec task-control-backend find /app -type d -maxdepth 3

# Goファイル一覧
docker exec task-control-backend find /app -name "*.go"

# ビルドエラーログ確認
docker exec task-control-backend cat /app/tmp/build-errors.log

# 手動ビルドテスト
docker exec task-control-backend go build -o /tmp/test-build .

# エラーログのみ表示
docker logs task-control-backend 2>&1 | grep -i "error\|panic\|fatal"

# Ginのルーティング確認
docker logs task-control-backend 2>&1 | grep "GIN-debug"
```

### フロントエンドのデバッグ

```bash
# Viteのログ確認
docker logs task-control-frontend

# リアルタイムでログ追跡
docker logs -f task-control-frontend

# package.json確認
docker exec task-control-frontend cat /app/package.json
```

### ネットワーク確認

```bash
# コンテナのIPアドレス確認
docker inspect task-control-backend | jq '.[0].NetworkSettings.Networks'

# ネットワーク一覧
docker network ls

# 特定ネットワークの詳細
docker network inspect task-control-app_task-control-network
```

### コンテナ内でシェル実行

```bash
# バックエンドコンテナに入る
docker exec -it task-control-backend sh

# フロントエンドコンテナに入る
docker exec -it task-control-frontend sh

# コンテナ内で実行（例: go version）
docker exec task-control-backend go version
```

---

## 開発Tips

### Airのホットリロード確認

```bash
# Airのログを確認
docker logs task-control-backend 2>&1 | grep "building\|running"

# ファイル変更を監視
docker logs -f task-control-backend
```

### 依存パッケージの追加

```bash
# 新しいGoパッケージを追加した場合
docker exec task-control-backend go get {package-name}

# 例: UUIDパッケージ追加
docker exec task-control-backend go get github.com/google/uuid

# go.mod更新
docker exec task-control-backend go mod tidy
```

### パフォーマンス確認

```bash
# APIレスポンスタイム計測
time curl http://localhost:8080/api/tasks

# 複数回実行して平均を確認
for i in {1..10}; do time curl -s http://localhost:8080/api/tasks > /dev/null; done
```

---

## トラブルシューティング

### 404エラーが出る場合

```bash
# 1. ログ確認
docker logs task-control-backend

# 2. ルーティング確認
docker logs task-control-backend 2>&1 | grep "GIN-debug"

# 3. 再ビルド
docker-compose down
docker-compose up --build
```

### データが保存されない場合

```bash
# 1. JSONファイルが存在するか確認
docker exec task-control-backend ls -la /app/data/

# 2. ファイルの内容確認
docker exec task-control-backend cat /app/data/tasks.json

# 3. 権限確認
docker exec task-control-backend ls -la /app/data/tasks.json
```

### コンテナが起動しない場合

```bash
# 1. ビルドログ確認
docker-compose up --build

# 2. エラー詳細確認
docker logs task-control-backend
docker logs task-control-frontend

# 3. 全てクリーンアップして再起動
docker-compose down
docker system prune -f
docker-compose up --build
```

---

## 環境情報

- **Backend**: http://localhost:8080
- **Frontend**: http://localhost:5173
- **API Base URL**: http://localhost:8080/api

### 使用技術
- Backend: Go (Gin framework)
- Frontend: Vue.js 3 + Vite
- Container: Docker + Docker Compose
- Hot Reload: Air (backend), Vite (frontend)
