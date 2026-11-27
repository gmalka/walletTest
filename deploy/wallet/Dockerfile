FROM golang:1.27.4-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/wallet ./cmd/wallet
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /wallet ./cmd/wallet

FROM alpine:3.24 AS wallet
COPY --from=build /wallet /wallet
USER 65532:65532
ENTRYPOINT ["/wallet"]
