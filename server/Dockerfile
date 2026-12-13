FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0 GOWORK=off
RUN go test -mod=readonly ./... && go build -mod=readonly -trimpath -ldflags="-s -w" -o /platform .

FROM alpine:3.22
RUN addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=builder /platform /usr/local/bin/platform
USER app
EXPOSE 7000
ENTRYPOINT ["/usr/local/bin/platform"]
