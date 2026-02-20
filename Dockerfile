FROM golang:1.25 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/auth_service ./cmd

FROM gcr.io/distroless/base-debian12

WORKDIR /app
COPY --from=build /bin/auth_service /app/auth_service
COPY migrations /app/migrations

ENV GRPC_ADDR=:9090
EXPOSE 9090

ENTRYPOINT ["/app/auth_service"]
