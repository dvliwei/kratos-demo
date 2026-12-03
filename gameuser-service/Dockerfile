FROM golang:1.26.1 AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN GOWORK=off go mod download
COPY . .
RUN GOWORK=off CGO_ENABLED=0 go build -trimpath -o /gameuser-service ./cmd/gameuser-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /gameuser-service /app/gameuser-service
COPY configs/config.docker.yaml /data/conf/config.yaml
EXPOSE 8110 9500
ENTRYPOINT ["/app/gameuser-service"]
CMD ["-conf", "/data/conf/config.yaml"]
