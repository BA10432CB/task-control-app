# Mac Todo App

Macのネイティブアプリ（メモ、カレンダー、リマインダー）を統合管理するTodoアプリケーション

## 技術スタック

- **バックエンド**: Golang (Gin)
- **フロントエンド**: Vue.js 3 + Vite
- **Mac連携**: AppleScript

## セットアップ

### 前提条件
- Docker & Docker Compose
- macOS 12 (Monterey) 以降

### 起動方法

1. リポジトリのクローン/移動
```bash
cd task-control-app

2. Dockerコンテナの起動
docker-compose up -d

3. アクセス
- フロントエンド: http://localhost:5173
- バックエンドAPI: http://localhost:8080

開発

# ログ確認
docker-compose logs -f

# コンテナの停止
docker-compose down

# 再ビルド
docker-compose up -d --build

ドキュメント

詳細な要件定義は ./requirements_definition.md を参照してください。