FROM golang:1.26-alpine AS single-stage
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/go-health .
USER 65534:65534
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=2s CMD wget -q -O /dev/null http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["/out/go-health"]

FROM alpine:3.23 AS runtime
WORKDIR /app
COPY --from=single-stage /out/go-health ./
USER 65534:65534
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=2s CMD wget -q -O /dev/null http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["/app/go-health"]
