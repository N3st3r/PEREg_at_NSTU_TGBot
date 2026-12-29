FROM golang:1.27.5-alpine AS builder

WORKDIR /app
RUN apk add --no-cache ca-certificates

COPY go.mod ./
COPY main.go nstu_auth.go ./
COPY frontend/index.html ./frontend/index.html

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /server .

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /server /server

ENV PORT=8080
EXPOSE 8080

ENTRYPOINT ["/server"]