FROM golang:1.24-alpine AS builder

WORKDIR /app

#COPY go.mod go.sum /app/
#RUN go mod download

COPY ./ /app/

RUN CGO_ENABLED=0 GOOS=linux go build -o ./auth ./cmd/auth

#FROM alpine:3.18
FROM scratch

WORKDIR /app

COPY --from=builder /app/configs configs/
COPY --from=builder /app/auth ./

ENTRYPOINT ["./auth"]