# Sirvi feedback: Go API + embeddable widget in one image.
# Build context: this directory (the root of the sirvi-feedback repository).
#   docker build -t sirvi-feedback .

# 1. Widget bundle (widget/dist/sirvi-feedback.js)
FROM node:24-alpine AS widget
WORKDIR /widget
COPY widget/package.json widget/package-lock.json ./
RUN npm ci --ignore-scripts --no-audit --no-fund
COPY widget/ ./
RUN npm run build

# 2. Static Go binary
# Same Go version as server/go.mod (CI reads it from there).
FROM golang:1.26-alpine AS server
WORKDIR /src
COPY server/go.mod ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/sirvi-feedback ./cmd/sirvi-feedback \
    && mkdir -p /out/data

# 3. Minimal runtime: no shell, runs as non-root
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=server /out/sirvi-feedback /sirvi-feedback
COPY --from=widget /widget/dist /widget
COPY --from=server --chown=nonroot:nonroot /out/data /data
ENV PORT=8080 \
    DATA_DIR=/data \
    WIDGET_DIR=/widget \
    TRUST_PROXY=true
EXPOSE 8080
VOLUME ["/data"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 CMD ["/sirvi-feedback", "healthcheck"]
ENTRYPOINT ["/sirvi-feedback"]
