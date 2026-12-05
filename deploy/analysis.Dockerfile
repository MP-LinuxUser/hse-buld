FROM golang:1.27.1 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /server ./cmd/analysis

FROM alpine:3.22
WORKDIR /app
COPY --from=build /server /app/server
EXPOSE 8082
ENTRYPOINT ["/app/server"]
