#!/bin/bash
# สลับฐานข้อมูลจากตัวใน VPS ไปใช้ Neon (รันบน VPS ไม่ต้องใช้ sudo)
# ถ้าขั้นไหนพังก่อนสลับ ของเดิมจะยังรันต่อเหมือนเดิม
set -euo pipefail
umask 077
cd "$(dirname "$0")"

# กันข้อมูลหาย: สคริปต์นี้ไม่ได้ย้ายข้อมูลเดิมไปด้วย
if docker compose ps --services | grep -qx db; then
  rooms=$(docker compose exec -T db psql -U moonoi -d moonoi -Atc 'SELECT count(*) FROM rooms' < /dev/null)
  if [ "$rooms" != 0 ]; then
    echo "ฐานข้อมูลใน VPS มี $rooms ห้องแล้ว ต้องย้ายข้อมูลก่อน จึงยังไม่สลับ"
    exit 1
  fi
fi

echo "วาง connection string จาก Neon แล้วกด Enter (จะไม่แสดงบนจอ)"
read -rs url
url=${url//$'\r'/}
if ! [[ $url =~ ^postgres(ql)?://[^[:space:]\'\"\$]+$ ]]; then
  echo "รูปแบบไม่ถูก ต้องขึ้นต้นด้วย postgresql:// และไม่มีเครื่องหมายคำพูด"
  exit 1
fi
url=${url/-pooler./.} # ใช้แบบต่อตรง เพราะ migration กับ pg_dump ไม่เหมาะกับ pooler

export NEON_URL="$url"
version=$(docker run --rm -e NEON_URL postgres:17-alpine \
  sh -c 'exec psql "$NEON_URL" -Atc "SHOW server_version_num"') || {
  echo "ต่อ Neon ไม่ได้ ตรวจ connection string อีกครั้ง"
  exit 1
}
major=$((version / 10000))
echo "Neon ใช้ PostgreSQL $major"
docker pull -q "postgres:$major-alpine" # ตัวสำรองข้อมูลต้องรุ่นเดียวกัน

{ grep -vE '^(DATABASE_URL|PG_MAJOR)=' .env; echo "DATABASE_URL=$url"; echo "PG_MAJOR=$major"; } > .env.new
echo "สร้างตารางใน Neon"
docker compose --env-file .env.new -f neon/compose.yaml run --rm migrate

mv .env.new .env
cp neon/compose.yaml compose.yaml
install -m 700 neon/backup.sh backup.sh
docker compose up -d --remove-orphans # ข้อมูลเก่ายังอยู่ใน volume moonoi_db_data

./backup.sh
echo "เสร็จแล้ว API ใช้ Neon อยู่"
