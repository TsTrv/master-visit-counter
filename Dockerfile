#Stage 1: compile the program
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 go build -o /app .

#Stage 2: the small final image
FROM alpine:3.23 
LABEL org.opencontainers.image.source=https://github.com/TsTrv/master-visit-counter
RUN adduser -D -H appuser
COPY --from=build /app /app
USER appuser
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -q -O /dev/null "http://127.0.0.1:${PORT:-8080}/health" || exit 1
CMD ["/app"]