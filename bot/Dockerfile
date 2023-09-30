FROM golang:alpine as build
WORKDIR /build
COPY . .
RUN ls -la
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./jobs/practice/get_all_practices

FROM alpine:3.17.3
WORKDIR /app
RUN apk add --no-cache python3 py3-pip curl wget tzdata
COPY --from=build /build .
CMD ["./main"]