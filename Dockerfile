FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /out/gateway ./cmd/gateway \
 && CGO_ENABLED=0 go build -o /out/sensorsim ./cmd/sensorsim

FROM gcr.io/distroless/static-debian12 AS sensorsim
COPY --from=build /out/sensorsim /sensorsim
USER nonroot
ENTRYPOINT ["/sensorsim"]

# Last stage is the default target, so a plain `docker build .` still gives the gateway.
FROM gcr.io/distroless/static-debian12 AS gateway
COPY --from=build /out/gateway /gateway
USER nonroot
ENTRYPOINT ["/gateway"]
