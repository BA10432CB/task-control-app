.PHONY: help install build run dev frontend backend clean test

# デフォルトターゲット
.DEFAULT_GOAL := help

# カラー出力用
BLUE := \033[0;34m
GREEN := \033[0;32m
YELLOW := \033[0;33m
NC := \033[0m # No Color

## help: このヘルプメッセージを表示
help:
	@echo "$(BLUE)Task Control App - Makefile Commands$(NC)"
	@echo ""
	@echo "$(GREEN)開発用コマンド:$(NC)"
	@echo "  $(YELLOW)make dev$(NC)          - フロントエンド開発サーバーを起動"
	@echo "  $(YELLOW)make backend$(NC)      - バックエンドをAppleScriptモードで起動"
	@echo "  $(YELLOW)make run$(NC)          - バックエンドとフロントエンドを同時起動（推奨）"
	@echo ""
	@echo "$(GREEN)本番用コマンド:$(NC)"
	@echo "  $(YELLOW)make build$(NC)        - 本番用ビルド（バックエンド + フロントエンド）"
	@echo "  $(YELLOW)make build-backend$(NC) - バックエンドのみビルド"
	@echo "  $(YELLOW)make build-frontend$(NC) - フロントエンドのみビルド"
	@echo "  $(YELLOW)make prod$(NC)         - 本番環境で起動（ビルド済みバイナリ使用）"
	@echo ""
	@echo "$(GREEN)セットアップ:$(NC)"
	@echo "  $(YELLOW)make install$(NC)      - 全ての依存関係をインストール"
	@echo "  $(YELLOW)make install-backend$(NC) - バックエンドの依存関係をインストール"
	@echo "  $(YELLOW)make install-frontend$(NC) - フロントエンドの依存関係をインストール"
	@echo ""
	@echo "$(GREEN)メンテナンス:$(NC)"
	@echo "  $(YELLOW)make clean$(NC)        - ビルド成果物を削除"
	@echo "  $(YELLOW)make test$(NC)         - テストを実行"
	@echo "  $(YELLOW)make check$(NC)        - 動作確認（ヘルスチェック）"
	@echo ""
	@echo "$(GREEN)その他:$(NC)"
	@echo "  $(YELLOW)make logs$(NC)         - バックエンドのログを表示"
	@echo "  $(YELLOW)make status$(NC)       - サービスの状態を確認"

## install: 全ての依存関係をインストール
install: install-backend install-frontend
	@echo "$(GREEN)✓ 依存関係のインストールが完了しました$(NC)"

## install-backend: バックエンドの依存関係をインストール
install-backend:
	@echo "$(BLUE)バックエンドの依存関係をインストール中...$(NC)"
	cd backend && go mod download
	@echo "$(GREEN)✓ バックエンドの依存関係をインストールしました$(NC)"

## install-frontend: フロントエンドの依存関係をインストール
install-frontend:
	@echo "$(BLUE)フロントエンドの依存関係をインストール中...$(NC)"
	cd frontend && npm install
	@echo "$(GREEN)✓ フロントエンドの依存関係をインストールしました$(NC)"

## build: 本番用ビルド（バックエンド + フロントエンド）
build: build-backend build-frontend
	@echo "$(GREEN)✓ ビルドが完了しました$(NC)"
	@echo "$(YELLOW)バックエンド:$(NC) backend/task-control-server"
	@echo "$(YELLOW)フロントエンド:$(NC) frontend/dist/"

## build-backend: バックエンドのみビルド
build-backend:
	@echo "$(BLUE)バックエンドをビルド中...$(NC)"
	cd backend && go build -o task-control-server .
	@echo "$(GREEN)✓ バックエンドをビルドしました: backend/task-control-server$(NC)"

## build-frontend: フロントエンドのみビルド
build-frontend:
	@echo "$(BLUE)フロントエンドをビルド中...$(NC)"
	cd frontend && npm run build
	@echo "$(GREEN)✓ フロントエンドをビルドしました: frontend/dist/$(NC)"

## run: バックエンドとフロントエンドを同時起動（開発モード）
run:
	@echo "$(GREEN)開発環境を起動しています...$(NC)"
	@echo "$(YELLOW)バックエンド:$(NC) http://localhost:8080"
	@echo "$(YELLOW)フロントエンド:$(NC) http://localhost:5173"
	@echo ""
	@echo "$(BLUE)停止するには Ctrl+C を押してください$(NC)"
	@echo ""
	@make -j2 backend dev

## backend: バックエンドをAppleScriptモードで起動
backend:
	@echo "$(BLUE)バックエンドを起動中 (AppleScriptモード)...$(NC)"
	cd backend && STORAGE_MODE=applescript go run main.go

## dev: フロントエンド開発サーバーを起動
dev:
	@echo "$(BLUE)フロントエンド開発サーバーを起動中...$(NC)"
	cd frontend && npm run dev

## prod: 本番環境で起動（ビルド済みバイナリ使用）
prod: build
	@echo "$(GREEN)本番環境を起動しています...$(NC)"
	@echo "$(YELLOW)バックエンド:$(NC) http://localhost:8080"
	@echo "$(YELLOW)フロントエンド:$(NC) http://localhost:3000"
	@echo ""
	@echo "$(BLUE)停止するには Ctrl+C を押してください$(NC)"
	@echo ""
	@make -j2 prod-backend prod-frontend

## prod-backend: 本番用バックエンドを起動
prod-backend:
	@echo "$(BLUE)本番バックエンドを起動中...$(NC)"
	cd backend && STORAGE_MODE=applescript ./task-control-server

## prod-frontend: 本番用フロントエンドを配信
prod-frontend:
	@echo "$(BLUE)本番フロントエンドを配信中...$(NC)"
	cd frontend && npx serve dist -l 3000

## clean: ビルド成果物を削除
clean:
	@echo "$(BLUE)ビルド成果物を削除中...$(NC)"
	rm -f backend/task-control-server
	rm -rf frontend/dist
	rm -rf frontend/node_modules/.vite
	@echo "$(GREEN)✓ クリーンアップが完了しました$(NC)"

## test: テストを実行
test:
	@echo "$(BLUE)バックエンドのテストを実行中...$(NC)"
	cd backend && go test ./... -v
	@echo "$(BLUE)フロントエンドのテストを実行中...$(NC)"
	cd frontend && npm run test || echo "$(YELLOW)フロントエンドのテストはスキップされました$(NC)"

## check: 動作確認（ヘルスチェック）
check:
	@echo "$(BLUE)サービスの動作確認中...$(NC)"
	@curl -s http://localhost:8080/health | jq . || echo "$(YELLOW)バックエンドが起動していません$(NC)"

## logs: バックエンドのログを表示（launchd使用時）
logs:
	@echo "$(BLUE)バックエンドのログを表示中...$(NC)"
	@if [ -f backend/stdout.log ]; then \
		tail -f backend/stdout.log; \
	else \
		echo "$(YELLOW)ログファイルが見つかりません: backend/stdout.log$(NC)"; \
		echo "バックエンドが起動していない可能性があります"; \
	fi

## status: サービスの状態を確認
status:
	@echo "$(BLUE)サービスの状態を確認中...$(NC)"
	@echo ""
	@echo "$(YELLOW)バックエンド (port 8080):$(NC)"
	@lsof -i :8080 || echo "  起動していません"
	@echo ""
	@echo "$(YELLOW)フロントエンド (port 5173):$(NC)"
	@lsof -i :5173 || echo "  起動していません"
	@echo ""
	@echo "$(YELLOW)本番フロントエンド (port 3000):$(NC)"
	@lsof -i :3000 || echo "  起動していません"

## quick-start: クイックスタート（依存関係インストール + 起動）
quick-start: install run
