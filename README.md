# go-mediaserver

Server-side media processing

## Building

You'll need Go, a C/C++ toolchain, `pkg-config` and `curl`, on macOS (arm64) or Debian trixie (amd64 or arm64):

```bash
make packages   # Installs what the libraries link with, from Homebrew or Debian
make            # Builds build/gomediaserver
make test
```

FFmpeg and the other libraries are downloaded from the [go-media](https://github.com/mutablelogic/go-media)
release which `go.mod` has, under the GPL. `make FFMPEG_LICENSE=lgpl` uses those under the LGPL, without x264 and x265.

- `make client` builds `build/client/gomediaserver`, without the server. It doesn't need the libraries.
- `make PREFIX=<folder>` uses libraries which are somewhere else, such as go-media's `build/install`.
- `make GOWORK=` uses a `go.work` in a parent directory.
