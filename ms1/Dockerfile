# build
FROM golang:1.23-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/ms1 ./cmd/api

# run
FROM alpine:3.20
WORKDIR /app
COPY --from=build /bin/ms1 /app/ms1
EXPOSE 5000
ENV PORT=5000
CMD ["/app/ms1"]
