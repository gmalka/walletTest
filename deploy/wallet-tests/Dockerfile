FROM golang:1.27.4-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/wallet-tests ./cmd/wallet-tests
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /wallet-tests ./cmd/wallet-tests

FROM alpine:3.24
COPY --from=build /wallet-tests /wallet-tests
ENTRYPOINT ["/bin/sh", "-c", "exec /wallet-tests > /results/wallet-tests.txt 2>&1"]
