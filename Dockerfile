# Stage: Build
FROM golang:1.27.4-trixie AS build

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o ./Bibliotheca

# Stage: Deploy

FROM debian:trixie-slim

WORKDIR /app

RUN mkdir /app/data

COPY --from=build /app/Bibliotheca /app/Bibliotheca

EXPOSE 8080

ENTRYPOINT ["/app/Bibliotheca"]
