FROM golang:1.25-alpine AS build
WORKDIR /app
RUN apk add --no-cache git build-base
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/auth-service ./cmd/auth-service

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=build /bin/auth-service /bin/auth-service
EXPOSE 8081
ENTRYPOINT ["/bin/auth-service"]
