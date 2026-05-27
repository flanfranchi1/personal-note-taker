#!/bin/sh

mkdir -p ~/.config/rclone
echo "$RCLONE_CONFIG_CONTENT" > ~/.config/rclone/rclone.conf

(
    echo "Starting backup process..."
    if [ -f /data/tasks.db ]; then
        sqlite3 /data/tasks.db".backup /tmp/tasks_backup.db"
        rm /tmp/tasks_backup.db
        echo "Backup completed."
    else
        echo "No database file found to backup."
    fi
) &

# Deixamos em primeiro plano para que a Fly.io saiba que o contêiner está ativo
exec ./tasker-api