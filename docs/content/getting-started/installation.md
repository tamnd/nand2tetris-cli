---
title: "Installation"
description: "Install n2t from a release, with go install, or from source."
weight: 20
---

## Prebuilt binaries

Every [release](https://github.com/tamnd/nand2tetris-cli/releases) carries archives for Linux, macOS,
and Windows on amd64 and arm64, plus deb, rpm, and apk packages for Linux.
Download, unpack, put `n2t` on your `PATH`, done. The `checksums.txt`
on each release is signed with keyless [cosign](https://docs.sigstore.dev/) if
you want to verify before running.

## With Go

```bash
go install github.com/tamnd/nand2tetris-cli/cmd/n2t@latest
```

That puts `n2t` in `$(go env GOPATH)/bin`, which is `~/go/bin` unless
you moved it. Make sure that directory is on your `PATH`.

## From source

```bash
git clone https://github.com/tamnd/nand2tetris-cli
cd nand2tetris-cli
make build        # produces ./bin/n2t
./bin/n2t version
```

## Container image

```bash
docker run --rm ghcr.io/tamnd/n2t:latest --help
```

## Checking the install

```bash
n2t version
```

prints the version and exits.
