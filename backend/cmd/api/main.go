package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"moonoi/internal/api"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("ยังไม่ได้ตั้ง DATABASE_URL")
	}
	origin := os.Getenv("ALLOWED_ORIGIN")
	if origin == "" {
		log.Fatal("ยังไม่ได้ตั้ง ALLOWED_ORIGIN")
	}

	ctx := context.Background()
	db, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Ping(ctx); err != nil {
		log.Fatal("ต่อฐานข้อมูลไม่ได้: ", err)
	}

	// ใน container ต้องตั้งเป็น :8080 ไม่อย่างนั้นเครื่องข้างนอก container เข้าไม่ถึง
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	// กุญแจลับของแจ้งเตือน ไม่ตั้งก็ใช้เว็บได้ แค่ไม่มีแจ้งเตือน
	handler, err := api.New(ctx, db, origin, os.Getenv("VAPID_PRIVATE_KEY"))
	if err != nil {
		log.Fatal("VAPID_PRIVATE_KEY ใช้ไม่ได้: ", err)
	}

	log.Println("เปิดที่", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}
