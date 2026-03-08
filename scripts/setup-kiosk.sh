#!/bin/bash
# ============================================================
# NewsAgent Signage - Raspberry Pi Kiosk Mode Setup
# ============================================================
# このスクリプトは Raspberry Pi 上で実行してください。
# Chromium をキオスクモードで起動し、サイネージを全画面表示します。
# ============================================================

set -e

SIGNAGE_URL="${SIGNAGE_URL:-http://localhost:3000}"

echo "============================="
echo " NewsAgent Signage Kiosk Setup"
echo "============================="

# 1. 必要パッケージのインストール
echo "[1/5] 必要パッケージをインストール中..."
sudo apt-get update -qq
sudo apt-get install -y -qq \
    chromium-browser \
    unclutter \
    xdotool

# 2. 自動ログイン設定
echo "[2/5] 自動ログインを設定中..."
sudo raspi-config nonint do_boot_behaviour B4

# 3. スクリーンセーバー無効化
echo "[3/5] スクリーンセーバーを無効化中..."
mkdir -p ~/.config/lxsession/LXDE-pi
cat > ~/.config/lxsession/LXDE-pi/autostart << 'EOF'
@lxpanel --profile LXDE-pi
@pcmanfm --desktop --profile LXDE-pi
@xset s off
@xset -dpms
@xset s noblank
@unclutter -idle 0.1 -root
@bash /home/pi/start-signage.sh
EOF

# 4. サイネージ起動スクリプト作成
echo "[4/5] 起動スクリプトを作成中..."
cat > ~/start-signage.sh << SCRIPT
#!/bin/bash
# Docker Compose でサービス起動
cd /home/pi/NewsAgent_Signage
docker compose up -d

# サービスの起動を待機
echo "サービス起動待ち..."
sleep 30

# Ollama にモデルをプル（初回のみ）
docker compose exec ollama ollama pull gemma:2b 2>/dev/null || true

# Chromium をキオスクモードで起動
chromium-browser \\
    --kiosk \\
    --no-first-run \\
    --disable-infobars \\
    --disable-session-crashed-bubble \\
    --disable-restore-session-state \\
    --disable-translate \\
    --noerrdialogs \\
    --incognito \\
    --disable-features=TranslateUI \\
    --check-for-update-interval=31536000 \\
    --autoplay-policy=no-user-gesture-required \\
    --start-fullscreen \\
    --window-size=1920,1080 \\
    "$SIGNAGE_URL"
SCRIPT

chmod +x ~/start-signage.sh

# 5. 完了
echo "[5/5] セットアップ完了！"
echo ""
echo "使用方法:"
echo "  1. docker compose up -d  でサービスを起動"
echo "  2. docker compose exec ollama ollama pull gemma:2b  でモデルDL"
echo "  3. reboot  で自動起動を確認"
echo ""
echo "サイネージURL: $SIGNAGE_URL"
