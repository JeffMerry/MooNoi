#!/bin/bash
# สำรองฐานข้อมูล MooNoi จาก Neon มาเก็บบน VPS ทุกวันผ่าน cron เก็บ 14 วันล่าสุด
set -euo pipefail
umask 077
export PATH=/usr/local/bin:/usr/bin:/bin
cd "$(dirname "$0")"

# pg_dump ต้องไม่เก่ากว่าฐานข้อมูล use-neon.sh จึงจดรุ่นไว้ให้
image="postgres:$(sed -n 's/^PG_MAJOR=//p' .env)-alpine"

dir="$HOME/backups/moonoi"
mkdir -p "$dir"
file="$dir/moonoi-$(date -u +%Y%m%dT%H%M%SZ).dump"

# เขียนชื่อชั่วคราวก่อน ถ้าพังกลางทางจะไม่มีไฟล์เสียปนกับไฟล์ดี
trap 'rm -f "$file.part"' EXIT
docker run --rm -m 128m --env-file .env "$image" \
  sh -c 'exec pg_dump -Fc --no-owner --no-acl "$DATABASE_URL"' > "$file.part"
docker run --rm -i -m 128m "$image" pg_restore --list < "$file.part" > /dev/null
mv "$file.part" "$file"

find "$dir" -name 'moonoi-*.dump' -mtime +14 -delete
echo "$(date -u +%FT%TZ) $(basename "$file") $(stat -c %s "$file") bytes"
