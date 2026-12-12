# Build on the builder host, not on the router.
# RouterOS hEX Refresh (EN7562CT) requires linux/arm/v5 images.
FROM --platform=$BUILDPLATFORM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
ARG TARGETOS=linux
ARG TARGETARCH=arm
ARG TARGETARM=5
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} GOARM=${TARGETARM} \
    go build -trimpath -ldflags="-s -w -buildid=" -o /out/payment-service . \
    && mkdir -p /out/certs /out/var/lib/hotspot

# scratch keeps the runtime image small; no shell or package manager.
FROM scratch
COPY --from=build /out/payment-service /payment-service
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/certs /certs
COPY --from=build /out/var/lib/hotspot /var/lib/hotspot
EXPOSE 8443 8444
HEALTHCHECK --interval=30s --timeout=5s --retries=3 CMD ["/payment-service", "healthcheck"]
ENTRYPOINT ["/payment-service"]
