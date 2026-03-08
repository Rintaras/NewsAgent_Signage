# 🖥️ NewsAgent Signage

研究室向けITニュース・デジタルサイネージシステム。  
RSS からニュースを取得し、ローカルLLM (Ollama) で要約してサイネージ向けUIに表示します。

## アーキテクチャ

```
[RSS Sources] → [Go Backend] → [Ollama LLM] → [Redis Cache]
                                                      ↓
                      [Chromium Kiosk] ← [Next.js Frontend]
```

| コンポーネント | 技術 |
|-------------|------|
| Backend | Go 1.22, Clean Architecture |
| RSS取得 | gofeed |
| LLM | Ollama + gemma:2b |
| Cache | Redis 7 Alpine |
| Frontend | Next.js 14, Three.js |
| 表示 | Raspberry Pi + Chromium Kiosk |

## クイックスタート

### 1. リポジトリのクローン

```bash
git clone <repository-url>
cd NewsAgent_Signage
cp .env.example .env
```

### 2. Docker Compose で起動

```bash
docker compose up -d
```

### 3. LLMモデルのダウンロード（初回のみ）

```bash
docker compose exec ollama ollama pull gemma:2b
```

### 4. ブラウザで確認

- **サイネージ画面**: http://localhost:3000
- **API**: http://localhost:8080/api/articles
- **ヘルスチェック**: http://localhost:8080/api/health

## 開発

### PC環境での開発

```bash
# 開発用設定で起動（取得間隔5分）
docker compose -f docker-compose.yml -f docker-compose.dev.yml up
```

### バックエンド単体開発

```bash
cd backend
# Redis と Ollama は docker compose で起動しておく
go run ./cmd/server
```

### フロントエンド単体開発

```bash
cd frontend
npm install
npm run dev
```

## Raspberry Pi デプロイ

### 前提条件

- Raspberry Pi 5 (8GB RAM 推奨)
- Raspberry Pi OS (64-bit)
- Docker & Docker Compose インストール済み
- SSD推奨（microSD可）

### セットアップ

```bash
# 1. プロジェクトを Raspberry Pi にコピー
scp -r . pi@<RPI_IP>:~/NewsAgent_Signage/

# 2. SSH で接続
ssh pi@<RPI_IP>

# 3. Kiosk モード設定
cd ~/NewsAgent_Signage
bash scripts/setup-kiosk.sh

# 4. 再起動で自動表示開始
sudo reboot
```

## ディレクトリ構成

```
NewsAgent_Signage/
├── backend/              # Go バックエンド (Clean Architecture)
│   ├── cmd/server/       # エントリポイント
│   └── internal/
│       ├── domain/       # ドメインモデル
│       ├── usecase/      # ユースケース
│       ├── infra/        # インフラ (RSS, LLM, Cache)
│       ├── handler/      # HTTP API
│       └── scheduler/    # 定期実行
├── frontend/             # Next.js フロントエンド
│   └── src/
│       ├── app/          # ページ
│       ├── components/   # UIコンポーネント
│       ├── hooks/        # カスタムHook
│       └── lib/          # ユーティリティ
├── scripts/              # デプロイスクリプト
├── docker-compose.yml    # 本番構成
└── docker-compose.dev.yml # 開発構成
```

## 環境変数

| 変数 | デフォルト | 説明 |
|------|-----------|------|
| `PORT` | `8080` | バックエンドポート |
| `REDIS_ADDR` | `redis:6379` | Redisアドレス |
| `OLLAMA_URL` | `http://ollama:11434` | Ollama URL |
| `OLLAMA_MODEL` | `gemma:2b` | 使用LLMモデル |
| `FETCH_INTERVAL` | `15m` | ニュース取得間隔 |
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080` | フロントエンドAPI URL |