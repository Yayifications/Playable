FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY apps/api ./apps/api
COPY database ./database
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/playable-api ./apps/api/cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/playable-catalog-bootstrap ./apps/api/cmd/catalog-bootstrap
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/playable-catalog-export ./apps/api/cmd/catalog-export
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/playable-catalog-import ./apps/api/cmd/catalog-import
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/playable-catalog-sync-worker ./apps/api/cmd/catalog-sync-worker

FROM alpine:3.21
RUN addgroup -S playable && adduser -S playable -G playable
USER playable
COPY --from=build /out/playable-api /usr/local/bin/playable-api
COPY --from=build /out/playable-catalog-bootstrap /usr/local/bin/playable-catalog-bootstrap
COPY --from=build /out/playable-catalog-export /usr/local/bin/playable-catalog-export
COPY --from=build /out/playable-catalog-import /usr/local/bin/playable-catalog-import
COPY --from=build /out/playable-catalog-sync-worker /usr/local/bin/playable-catalog-sync-worker
EXPOSE 8080
ENTRYPOINT ["playable-api"]
