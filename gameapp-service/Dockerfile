FROM golang:1.24.6 AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN GOPROXY=https://goproxy.cn go mod download

COPY . .
RUN GOPROXY=https://goproxy.cn make build

FROM debian:stable-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
		ca-certificates \
        netbase \
        && rm -rf /var/lib/apt/lists/* \
        && apt-get autoremove -y && apt-get autoclean -y

COPY --from=builder /src/bin /app

WORKDIR /app

EXPOSE 8088
EXPOSE 9200
VOLUME /data/conf

CMD ["./gameapp-service", "-conf", "/data/conf"]
