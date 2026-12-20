FROM golang:1.26-alpine AS modules

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
FROM modules AS development
RUN go install github.com/air-verse/air@v1.61.7
RUN ln -s /src/tmp/golang-migration /src/golang-migration
CMD ["air", "-c", ".air.toml"]

FROM modules AS build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/golang-migration .

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/golang-migration ./golang-migration
EXPOSE 8000
CMD ["./golang-migration"]
