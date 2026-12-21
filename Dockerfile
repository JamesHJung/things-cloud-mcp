FROM golang:1.27-alpine AS builder

# git is what lets the Go toolchain stamp the commit into the binary. Without it
# the build succeeds silently and the server reports "unknown", which is how the
# running deployment lost its identity. safe.directory is needed because the
# copied tree is owned by a different user than the build, and git (and so Go)
# refuses to read it otherwise.
RUN apk add --no-cache gcc musl-dev git \
 && git config --global --add safe.directory /app

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# A build context with no .git cannot be stamped. Two ways that happens:
#  - a remote git context (docker build https://...git#main), where BuildKit
#    drops .git unless given --build-arg BUILDKIT_CONTEXT_KEEP_GIT_DIR=1;
#  - an exported folder or tarball, where the commit has to be passed by hand:
#    docker build --build-arg VERSION=$(git rev-parse --short HEAD) .
# A stamped revision still wins over VERSION when both are present.
ARG VERSION=
RUN CGO_ENABLED=1 go build -ldflags "-X main.version=${VERSION}" -o things-server ./server/
# The one-off sync-database repair tool. Shipped in the image because the
# database lives in the container's /data volume, where the host may well have
# no Go toolchain of its own:
#   docker exec <container> things-rebuild -diagnose
RUN CGO_ENABLED=1 go build -o things-rebuild ./cmd/rebuild/

FROM alpine:latest
# bash is here for operators, not the server. The image now ships
# things-rebuild, an interactive repair tool, and Synology's Container Manager
# opens a container shell by launching /bin/bash with no way to change the
# command — on a bare Alpine image that fails outright, leaving the tool
# unreachable without SSH to the host. Costs a couple of MB.
RUN apk add --no-cache ca-certificates bash
COPY --from=builder /app/things-server /usr/local/bin/things-server
COPY --from=builder /app/things-rebuild /usr/local/bin/things-rebuild

RUN mkdir -p /data

EXPOSE 8080
CMD ["things-server"]
