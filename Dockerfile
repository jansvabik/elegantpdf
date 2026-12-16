# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.26-trixie@sha256:d4ca7b1da911392371dfaa6475e733b7a6426da36ab8d28ccc7b0899c8191cf9 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /elegantpdf ./cmd/elegantpdf

# Not distroless: Chrome needs its system libraries.
FROM chromedp/headless-shell:159.0.8154.59@sha256:fe9b51771f64909f53ecc9386f2b459ffc671a829f780d8d55ae2b898ab2291f
# Scripts that the built-in fonts do not cover (Cyrillic, Greek, Arabic, emoji…).
RUN apt-get update \
    && apt-get install -y --no-install-recommends fonts-noto-core fonts-noto-color-emoji \
    && rm -rf /var/lib/apt/lists/*
COPY --from=build /elegantpdf /usr/local/bin/elegantpdf
# Docker's default profile blocks the calls Chrome's own sandbox needs, so the
# container is the sandbox. Run it without extra privileges.
ENV ELEGANTPDF_CHROME=/headless-shell/headless-shell \
    ELEGANTPDF_NO_SANDBOX=1 \
    HOME=/tmp
USER 65532:65532
WORKDIR /work
ENTRYPOINT ["elegantpdf"]
