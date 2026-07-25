FROM golang:1.25.12 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN GOPROXY=https://goproxy.cn,direct go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -tags timetzdata -o /usr/local/bin/radar ./cmd/radar

FROM scratch

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /usr/local/bin/radar /radar

ENTRYPOINT ["/radar"]
