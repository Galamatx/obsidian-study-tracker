#!/bin/sh
# Автозапуск на Mac через launchd: сервис стартует при входе в систему
# и поднимается заново, если упал.
set -eu

label="com.galamatx.obsidian-study-tracker"
repo="$(cd "$(dirname "$0")/.." && pwd)"
plist="$HOME/Library/LaunchAgents/$label.plist"
log="$HOME/Library/Logs/obsidian-study-tracker.log"
domain="gui/$(id -u)"

stop() {
    launchctl bootout "$domain/$label" 2>/dev/null || return 0
    # bootout не ждёт, пока программа закроется, а порт ещё занят
    i=0
    while launchctl print "$domain/$label" >/dev/null 2>&1 && [ "$i" -lt 20 ]; do
        sleep 0.5
        i=$((i + 1))
    done
}

case "${1:-}" in
on)
    mkdir -p "$(dirname "$plist")" "$(dirname "$log")"
    # Токена здесь нет: make сам прочитает .env, как и при обычном запуске.
    cat > "$plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key><string>$label</string>
    <key>ProgramArguments</key>
    <array>
        <string>/usr/bin/make</string>
        <string>-C</string>
        <string>$repo</string>
        <string>start</string>
    </array>
    <key>RunAtLoad</key><true/>
    <key>KeepAlive</key><true/>
    <key>ThrottleInterval</key><integer>30</integer>
    <key>StandardOutPath</key><string>$log</string>
    <key>StandardErrorPath</key><string>$log</string>
</dict>
</plist>
EOF
    stop
    launchctl bootstrap "$domain" "$plist"
    echo "Автозапуск включён, лог: $log"
    ;;
off)
    stop
    rm -f "$plist"
    echo "Автозапуск выключен"
    ;;
*)
    echo "Использование: $0 on|off" >&2
    exit 1
    ;;
esac
