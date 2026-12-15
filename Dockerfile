FROM golang:1.27.5-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY migrations ./migrations
RUN CGO_ENABLED=0 go build -trimpath -o /out/lexicon-api ./cmd/api && CGO_ENABLED=0 go build -trimpath -o /out/lexicon ./cmd/lexicon

FROM debian:trixie-slim
RUN useradd --system --uid 10001 lexicon
COPY --from=build /out/ /usr/local/bin/
COPY web /app/web
WORKDIR /app
USER lexicon
ENV WEB_DIR=/app/web LISTEN_ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["lexicon-api"]
CMD ["serve"]
