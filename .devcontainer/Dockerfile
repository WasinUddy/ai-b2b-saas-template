# syntax=docker/dockerfile:1

# Dev container toolchain. Versions match go.mod (Go 1.26.11), CI and webui
# engines (Node 24), webui/package.json (pnpm 11.25.0), and mise.toml.
# Bases are the public multi-arch images already pinned by the production
# Dockerfile (golang:1.26.11 and node:24). SQLite is embedded, so there is no
# sidecar. Checkout-dependent installs stay in post-create.sh.

FROM golang:1.26.11-bookworm

COPY --from=node:24-bookworm /usr/local/ /usr/local/

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates git jq make \
    && rm -rf /var/lib/apt/lists/* \
    && npm install -g pnpm@11.25.0 \
    && go version \
    && node --version \
    && pnpm --version

ARG USERNAME=vscode
ARG USER_UID=1000
ARG USER_GID=1000
RUN groupadd --gid "${USER_GID}" "${USERNAME}" \
    && useradd --uid "${USER_UID}" --gid "${USER_GID}" --create-home --shell /bin/bash "${USERNAME}"

ENV GOTOOLCHAIN=local
USER ${USERNAME}
