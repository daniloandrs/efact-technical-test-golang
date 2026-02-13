FROM golang:1.23-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /bin/ms2 ./cmd/ms2

FROM alpine:3.20
WORKDIR /app
COPY --from=build /bin/ms2 /app/ms2
CMD ["/app/ms2"]
