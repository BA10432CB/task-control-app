# 本番環境セットアップガイド（AppleScriptモード）

## 概要

本番環境では、macOSネイティブアプリ（Notes/Calendar/Reminders）とブラウザUIを統合して使用します。

```
ブラウザUI (Vue.js)
    ↓ HTTP API
Go バックエンド (AppleScriptモード)
    ↓ AppleScript
macOSアプリ (Notes/Calendar/Reminders)
```

---

## 前提条件

### 必須

- **macOS**: Ventura (13.x) 以降推奨
- **Go**: 1.21 以上
- **Node.js**: 18.x 以上
- **Git**: バージョン管理用

### 確認コマンド

```bash
# Go のバージョン確認
go version

# Node.js のバージョン確認
node --version

# npm のバージョン確認
npm --version
```

### インストールが必要な場合

```bash
# Homebrew でインストール
brew install go node
```

---

## セットアップ手順

### 1. プロジェクトのクローン（初回のみ）

```bash
# プロジェクトディレクトリに移動
cd ~/personal/task-control-app

# または、新規クローンの場合
git clone <repository-url>
cd task-control-app
```

### 2. バックエンドの準備

```bash
# バックエンドディレクトリに移動
cd backend

# 依存関係のインストール
go mod download

# 動作確認（オプション）
go build -o task-control-server .
```

### 3. フロントエンドの準備

```bash
# フロントエンドディレクトリに移動
cd ../frontend

# 依存関係のインストール
npm install

# ビルド（本番用）
npm run build
```

---

## 起動方法

### パターンA: 開発モード（推奨）

2つのターミナルを使用します。

#### ターミナル1: バックエンド起動

```bash
cd ~/personal/task-control-app/backend

# AppleScriptモードで起動
STORAGE_MODE=applescript go run main.go
```

起動成功のログ:
```
2025/12/26 14:30:00 Starting with storage mode: applescript
2025/12/26 14:30:00 Using AppleScript repositories (macOS app integration)
[GIN-debug] Listening and serving HTTP on :8080
```

#### ターミナル2: フロントエンド起動

```bash
cd ~/personal/task-control-app/frontend

# 開発サーバー起動
npm run dev
```

起動成功のログ:
```
VITE v5.0.0  ready in 500 ms

➜  Local:   http://localhost:5173/
➜  Network: use --host to expose
```

### パターンB: 本番モード（ビルド済みバイナリ）

#### バックエンドのビルド

```bash
cd ~/personal/task-control-app/backend

# バイナリをビルド
go build -o task-control-server .

# 実行
STORAGE_MODE=applescript ./task-control-server
```

#### フロントエンドの配信

```bash
cd ~/personal/task-control-app/frontend

# 本番ビルド
npm run build

# ビルドされたファイルを配信（例: Nginx/Apache）
# または、シンプルなHTTPサーバーで確認
npx serve dist
```

---

## 使用方法

### 1. ブラウザアクセス

開発モード:
```
http://localhost:5173
```

本番モード（serve使用時）:
```
http://localhost:3000
```

### 2. 初回起動時の設定

#### macOSのアクセス許可

初回起動時、以下のダイアログが表示される場合があります:

```
"ターミナル" が "Notes" へのアクセスを求めています。
```

→ **「OK」をクリックして許可**

同様に Calendar.app と Reminders.app へのアクセス許可も求められます。

#### macOSアプリの確認

以下のフォルダ/カレンダー/リストが自動作成されます:

- **Notes.app**: iCloud → Tasks フォルダ
- **Calendar.app**: Tasks カレンダー
- **Reminders.app**: Tasks リスト

確認方法:
```bash
# Notes.appを開く
open -a Notes

# Calendar.appを開く
open -a Calendar

# Reminders.appを開く
open -a Reminders
```

### 3. 基本操作

#### タスク管理

1. ブラウザでタスクを作成
2. Notes.appの「Tasks」フォルダに自動保存
3. Notes.app上でも確認・編集可能

#### ミーティング管理

1. ブラウザでミーティングを作成
2. Calendar.appの「Tasks」カレンダーに自動保存
3. Calendar.app上でも確認・編集可能

#### リマインダー管理

1. ブラウザでリマインダーを作成
2. Reminders.appの「Tasks」リストに自動保存
3. Reminders.app上でも確認・編集可能

---

## データのエクスポート/インポート

### エクスポート（データのバックアップ）

1. ブラウザで「エクスポート」ボタンをクリック
2. `task-control-export-YYYYMMDD-HHmmss.json` がダウンロードされる
3. このファイルには以下が含まれます:
   - Notes.app のタスクデータ
   - Calendar.app のミーティングデータ
   - Reminders.app のリマインダーデータ

### インポート（データの復元・共有）

1. ブラウザで「インポート」ボタンをクリック
2. エクスポートしたJSONファイルを選択
3. インポートモードを選択:
   - **マージ**: 新規データのみ追加（推奨）
   - **更新**: 既存データを更新＋新規追加
   - **置換**: 全データを削除して置換（注意）
4. 「インポート」実行

### 端末間でのデータ共有

#### 例: 会社のMac → 自宅のMac

**会社のMacで**:
1. エクスポート機能でJSONファイルをダウンロード
2. iCloud Drive/Dropbox/Google Drive に保存
   または、メールで自分宛に送信

**自宅のMacで**:
1. 本番環境をセットアップ（このガイド通り）
2. JSONファイルをダウンロード
3. インポート機能で読み込み（マージモード推奨）

---

## バックグラウンド実行（オプション）

常時起動したい場合の設定方法です。

### launchd を使用（macOS推奨）

#### 1. plistファイルの作成

```bash
# ファイルを作成
nano ~/Library/LaunchAgents/com.task-control.backend.plist
```

以下の内容を記述:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.task-control.backend</string>

    <key>ProgramArguments</key>
    <array>
        <string>/Users/tanakatoshimitsu/personal/task-control-app/backend/task-control-server</string>
    </array>

    <key>EnvironmentVariables</key>
    <dict>
        <key>STORAGE_MODE</key>
        <string>applescript</string>
    </dict>

    <key>WorkingDirectory</key>
    <string>/Users/tanakatoshimitsu/personal/task-control-app/backend</string>

    <key>StandardOutPath</key>
    <string>/Users/tanakatoshimitsu/personal/task-control-app/backend/stdout.log</string>

    <key>StandardErrorPath</key>
    <string>/Users/tanakatoshimitsu/personal/task-control-app/backend/stderr.log</string>

    <key>RunAtLoad</key>
    <true/>

    <key>KeepAlive</key>
    <true/>
</dict>
</plist>
```

#### 2. サービスの登録と起動

```bash
# launchd に登録
launchctl load ~/Library/LaunchAgents/com.task-control.backend.plist

# 起動確認
launchctl list | grep task-control

# サービスの停止
launchctl unload ~/Library/LaunchAgents/com.task-control.backend.plist
```

#### 3. ログの確認

```bash
# 標準出力
tail -f ~/personal/task-control-app/backend/stdout.log

# エラーログ
tail -f ~/personal/task-control-app/backend/stderr.log
```

---

## トラブルシューティング

### 問題1: AppleScriptのアクセス許可エラー

**エラーメッセージ**:
```
Failed to create AppleScriptTaskRepository: execution error
```

**解決方法**:
1. システム設定 → プライバシーとセキュリティ → オートメーション
2. 「ターミナル」または「Go」を探す
3. Notes/Calendar/Reminders へのアクセスを許可

### 問題2: ポート競合エラー

**エラーメッセージ**:
```
bind: address already in use
```

**解決方法**:
```bash
# 8080ポートを使用しているプロセスを確認
lsof -i :8080

# プロセスを終了
kill -9 <PID>
```

### 問題3: データが表示されない

**確認項目**:

1. **バックエンドのモード確認**:
   ```bash
   # ログを確認
   # "Using AppleScript repositories" が表示されているか
   ```

2. **macOSアプリの確認**:
   ```bash
   # Tasksフォルダ/カレンダー/リストが存在するか
   open -a Notes
   open -a Calendar
   open -a Reminders
   ```

3. **API接続確認**:
   ```bash
   # ヘルスチェック
   curl http://localhost:8080/health

   # タスク一覧取得
   curl http://localhost:8080/api/tasks
   ```

### 問題4: フロントエンドが起動しない

**解決方法**:
```bash
cd frontend

# node_modules を削除して再インストール
rm -rf node_modules
npm install

# キャッシュをクリア
npm cache clean --force
npm install
```

---

## メンテナンス

### バックアップ

定期的にエクスポート機能でデータをバックアップすることを推奨します。

```bash
# 手動バックアップディレクトリの作成
mkdir -p ~/Backups/task-control

# ブラウザからエクスポートしたファイルを保存
# → ~/Backups/task-control/ に移動
```

### アップデート

```bash
# リポジトリの更新
cd ~/personal/task-control-app
git pull

# バックエンドの依存関係更新
cd backend
go mod download
go build -o task-control-server .

# フロントエンドの依存関係更新
cd ../frontend
npm install
npm run build
```

---

## 参考情報

### ディレクトリ構成

```
task-control-app/
├── backend/
│   ├── main.go                    # エントリーポイント
│   ├── applescript/               # AppleScript実装
│   │   ├── executor.go
│   │   ├── notes.go
│   │   ├── calendar.go
│   │   └── reminders.go
│   ├── repository/                # リポジトリ実装
│   │   ├── json_*_repository.go   # JSON実装
│   │   └── applescript_*_repository.go  # AppleScript実装
│   └── task-control-server        # ビルド済みバイナリ
├── frontend/
│   ├── src/
│   ├── dist/                      # ビルド済みファイル
│   └── package.json
└── PRODUCTION_SETUP.md            # このファイル
```

### 環境変数

| 変数名 | 値 | 説明 |
|--------|-----|------|
| `STORAGE_MODE` | `applescript` | AppleScriptモードで起動 |
| `STORAGE_MODE` | `json` (デフォルト) | JSONファイルモードで起動 |

### ポート番号

| サービス | ポート | 用途 |
|---------|--------|------|
| バックエンド | 8080 | API サーバー |
| フロントエンド（開発） | 5173 | Vite 開発サーバー |
| フロントエンド（本番） | 3000 | serve での配信時 |

### API エンドポイント

| エンドポイント | メソッド | 説明 |
|---------------|---------|------|
| `/health` | GET | ヘルスチェック |
| `/api/tasks` | GET | タスク一覧取得 |
| `/api/tasks` | POST | タスク作成 |
| `/api/meetings` | GET | ミーティング一覧取得 |
| `/api/reminders` | GET | リマインダー一覧取得 |
| `/api/export` | GET | データエクスポート |
| `/api/import` | POST | データインポート |

---

## サポート

問題が発生した場合は、以下を確認してください:

1. **ログの確認**:
   ```bash
   # バックエンドログ
   cd ~/personal/task-control-app/backend
   # ターミナルの出力を確認

   # launchd使用時
   tail -f stdout.log
   tail -f stderr.log
   ```

2. **システム要件の確認**:
   - macOS バージョン
   - Go バージョン
   - Node.js バージョン
   - ディスク空き容量

3. **macOSアプリの状態確認**:
   - Notes.app が起動できるか
   - Calendar.app が起動できるか
   - Reminders.app が起動できるか

---

## まとめ

本番環境での起動方法:

```bash
# 1. バックエンド起動
cd ~/personal/task-control-app/backend
STORAGE_MODE=applescript go run main.go

# 2. フロントエンド起動（別ターミナル）
cd ~/personal/task-control-app/frontend
npm run dev

# 3. ブラウザアクセス
open http://localhost:5173
```

これで、ブラウザUIからmacOSネイティブアプリ（Notes/Calendar/Reminders）を管理できます！
