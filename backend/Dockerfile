FROM golang:1.26-alpine AS build
ENV CGO_ENABLED=0
# goose ใช้รัน migration ตัดไดรเวอร์ฐานข้อมูลอื่นที่ไม่ใช้ออกให้ไฟล์เล็ก
RUN go install -ldflags="-s -w" -tags="no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb" github.com/pressly/goose/v3/cmd/goose@v3.30.2
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /go/bin/goose /
COPY migrations /migrations
CMD ["/api"]
