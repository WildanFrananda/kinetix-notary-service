FROM golang:1.27-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e

ENV GOTOOLCHAIN=local \
    CGO_ENABLED=0

RUN apt-get update \
    && apt-get install -y --no-install-recommends python3-venv unzip \
    && rm -rf /var/lib/apt/lists/*

COPY bin/install-toolchain /opt/toolchain/bin/install-toolchain
COPY toolchain/slither-requirements.txt /opt/toolchain/toolchain/slither-requirements.txt
RUN sh /opt/toolchain/bin/install-toolchain /usr/local/bin foundry abigen protobuf sqlc lint analysis bun \
    && go clean -cache -modcache

WORKDIR /workspace
