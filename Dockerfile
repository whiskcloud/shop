FROM scratch AS whisk-shop-b2b

FROM scratch AS whisk-commerce-engine

FROM scratch AS whisk-content-engine

FROM golang:1.27-alpine AS server
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server .

FROM node:24-trixie-slim AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY --from=whisk-shop-b2b / node_modules/@whisk/shop-b2b/
COPY . .
RUN node scripts/shop.mjs shop

FROM gcr.io/distroless/static-debian13:nonroot
WORKDIR /app
COPY --from=build /app/build ./
COPY --from=server /out/server ./server
COPY --from=whisk-commerce-engine --chmod=755 / ./engine/
COPY --from=whisk-content-engine --chmod=755 / ./engine/
USER nonroot
EXPOSE 8080
# doctor: allow W140 W141
ENTRYPOINT ["/app/server"]
