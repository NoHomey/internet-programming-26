FROM golang:1.26.4 AS builder

RUN mkdir /app

WORKDIR /app

COPY go.mod .

COPY main.go .

RUN go mod tidy

RUN CGO_ENABLED=0 go build -o server main.go

FROM alpine:3.24.4

COPY --from=builder /app/server ./server

ENV DB_HOST=host.docker.internal
ENV DB_NAME=ivo

EXPOSE 8080

CMD ["./server", "postgres", "pass"]