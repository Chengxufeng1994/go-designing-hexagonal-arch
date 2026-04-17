FROM golang:1.26.1 AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/topologyinventory ./cmd/app

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /out/topologyinventory /app/topologyinventory
COPY --from=builder /src/config /app/config

EXPOSE 8080

ENTRYPOINT ["/app/topologyinventory"]
