# Build multi-stage static binaries for POKD sovereign L1 and auxiliary daemons
FROM golang:1.27-bookworm AS builder

WORKDIR /src
COPY go.work go.work.sum* ./
COPY chain/ chain/
COPY per/ per/
COPY sdk/go/ sdk/go/
COPY services/settlement-adapters/ services/settlement-adapters/
COPY services/reality/ services/reality/
COPY node/home/ node/home/

RUN cd chain && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/pokdd ./cmd/pokdd \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/mobilegw ./cmd/mobilegw \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/evtwebhook ./cmd/evtwebhook \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/reconcilectl ./cmd/reconcilectl \
 && cd /src/node/home && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/pokd-home ./cmd/pokd-home \
 && cd /src/services/reality && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/realityd ./cmd/realityd

RUN GOBIN=/out CGO_ENABLED=0 GOOS=linux go install cosmossdk.io/tools/cosmovisor/cmd/cosmovisor@v1.7.1

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl jq tini \
 && rm -rf /var/lib/apt/lists/* \
 && groupadd --gid 10001 pokd \
 && useradd --uid 10001 --gid pokd --create-home --home-dir /home/pokd --shell /usr/sbin/nologin pokd \
 && mkdir -p /var/lib/pokd /etc/pokd && chown -R pokd:pokd /var/lib/pokd /etc/pokd

COPY --from=builder /out/pokdd /usr/local/bin/pokdd
COPY --from=builder /out/mobilegw /usr/local/bin/mobilegw
COPY --from=builder /out/evtwebhook /usr/local/bin/evtwebhook
COPY --from=builder /out/reconcilectl /usr/local/bin/reconcilectl
COPY --from=builder /out/pokd-home /usr/local/bin/pokd-home
COPY --from=builder /out/realityd /usr/local/bin/realityd
COPY --from=builder /out/cosmovisor /usr/local/bin/cosmovisor

USER pokd
WORKDIR /var/lib/pokd
ENTRYPOINT ["/usr/bin/tini", "--"]
CMD ["pokdd", "version"]
