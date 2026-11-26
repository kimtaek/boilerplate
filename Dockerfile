FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/boilerplate ./bin

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S -g 10001 boilerplate && adduser -S -u 10001 -G boilerplate boilerplate
WORKDIR /app
COPY --from=build /out/boilerplate ./boilerplate
RUN mkdir -p data/files && chown -R boilerplate:boilerplate /app
ENV BOILERPLATE_ADDR=0.0.0.0 BOILERPLATE_PORT=8080 BOILERPLATE_MODE=prod
VOLUME /app/data
EXPOSE 8080 8081
USER boilerplate
ENTRYPOINT ["/app/boilerplate"]
