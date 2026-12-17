# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.26-trixie@sha256:d4ca7b1da911392371dfaa6475e733b7a6426da36ab8d28ccc7b0899c8191cf9 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /elegantpdf ./cmd/elegantpdf

# Typst's official static build, pinned and checked by the script.
FROM --platform=$BUILDPLATFORM golang:1.26-trixie@sha256:d4ca7b1da911392371dfaa6475e733b7a6426da36ab8d28ccc7b0899c8191cf9 AS typst
RUN apt-get update \
    && apt-get install -y --no-install-recommends xz-utils \
    && rm -rf /var/lib/apt/lists/*
COPY scripts/install-typst.sh /
ARG TARGETARCH
RUN /install-typst.sh /typst "$TARGETARCH"

# Two static binaries need no operating system. Fonts for scripts the
# built-in ones lack (emoji, Chinese…) can be mounted and passed with
# -font-path.
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=typst /typst/typst /usr/local/bin/typst
COPY --from=build /elegantpdf /usr/local/bin/elegantpdf
ENV ELEGANTPDF_TYPST=/usr/local/bin/typst \
    HOME=/tmp
WORKDIR /work
ENTRYPOINT ["elegantpdf"]
