#!/bin/bash
set -e

# === Config ===
# Prod server (bitrix)
PROD_HOST="45.128.207.240"
PROD_USER="admin"
PROD_PATH="/var/www/admin/data/www/apps.yug-avto.ru"
SSH_KEY="$HOME/.ssh/remote_server"

# === Deploy htest → prod (Bitrix PHP files) ===
echo "=== Deploy: htest → prod ==="

# Get list of changed files in htest compared to last deploy
# (tracked in .deploy-hash file)
LAST_DEPLOY=".deploy-hash"
CURRENT_HASH=$(git log -1 --format=%H -- htest/)

if [ -f "$LAST_DEPLOY" ]; then
    LAST_HASH=$(cat "$LAST_DEPLOY")
    CHANGED=$(git diff --name-only "$LAST_HASH" HEAD -- htest/ 2>/dev/null || echo "htest/")
else
    CHANGED="htest/"
fi

echo "Files to deploy:"
echo "$CHANGED" | while read -r FILE; do
    [ -z "$FILE" ] && continue
    echo "  $FILE"
done

# Copy files via rsync over SSH
if [ -n "$CHANGED" ]; then
    echo "Syncing to $PROD_HOST..."
    
    # Build rsync filter: strip htest/h.avatr-yugavto.ru/ prefix -> relative to prod
    echo "$CHANGED" | while read -r FILE; do
        [ -z "$FILE" ] && continue
        # htest/h.avatr-yugavto.ru/some/file.php → some/file.php
        REL_PATH="${FILE#htest/h.avatr-yugavto.ru/}"
        [ "$REL_PATH" = "$FILE" ] && continue  # skip non-htest files
        
        LOCAL="htest/h.avatr-yugavto.ru/$REL_PATH"
        REMOTE="$PROD_USER@$PROD_HOST:$PROD_PATH/$REL_PATH"
        
        # Create remote dir and copy file
        ssh -i "$SSH_KEY" "$PROD_USER@$PROD_HOST" "mkdir -p \"$(dirname "$PROD_PATH/$REL_PATH")\""
        rsync -e "ssh -i $SSH_KEY" -az "$LOCAL" "$REMOTE"
        echo "  → $REL_PATH"
    done
fi

# Save deploy hash
git log -1 --format=%H -- htest/ > "$LAST_DEPLOY"
echo "=== Deploy complete ==="
