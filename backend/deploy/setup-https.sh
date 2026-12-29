#!/bin/bash
# เปิดเว็บ moonoi.duckdns.org ใน Nginx และขอใบรับรอง HTTPS (รันครั้งเดียวด้วย sudo)
# ไม่แตะไฟล์ของเว็บอื่น ถ้าค่าตั้งผิดจะถอยกลับโดยไม่ reload Nginx
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
site=/etc/nginx/sites-available/moonoi
link=/etc/nginx/sites-enabled/moonoi

# มีอยู่แล้วแปลว่า certbot อาจแก้ไปแล้ว ไม่เขียนทับ
if [ ! -e "$site" ]; then
  install -m 644 "$here/nginx-moonoi" "$site"
fi
ln -sfn "$site" "$link"

if ! nginx -t; then
  rm -f "$link"
  echo "ค่าตั้ง Nginx ไม่ผ่าน ถอยกลับแล้ว เว็บเดิมไม่กระทบ"
  exit 1
fi
systemctl reload nginx

certbot --nginx -d moonoi.duckdns.org --redirect
echo "เสร็จแล้ว: https://moonoi.duckdns.org"
