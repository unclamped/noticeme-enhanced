# noticeme-enhanced - an IRC highlight dispatcher for soju

> **disclaimer**
>
> this is an unofficial fork of [noticeme](https://git.sixfoisneuf.fr/noticeme) with additional features. it is provided as-is, with no guarantees of correctness, stability, or continued maintenance. support is not guaranteed. **do not contact the original author about issues specific to this fork** — bug reports and patches should be directed to this repository only.

*noticeme-enhanced* is an automated IRC client that runs a command when your nick is highlighted in a channel or when you receive a private message.

It requires the bouncer to support the `soju.im/bouncer-networks` network extension, which is only supported by [Soju](https://soju.im).

The IRC client library comes from [senpai](https://sr.ht/~taiite/senpai/).

## Changes from upstream

- **`privmsg` config option**: private messages no longer unconditionally trigger the command. Set `privmsg = true` to enable triggering on PMs.
- **Extra script arguments**: the command now receives five arguments instead of one:
  - `$1` — formatted message string, e.g. `[network/private] <author> text` (backward compatible)
  - `$2` — network ID (empty string for single-network setups)
  - `$3` — channel name, or the sender's nick for private messages
  - `$4` — author nick
  - `$5` — raw message text

## Installation

```
$ git clone https://github.com/unclamped/noticeme-enhanced
$ cd noticeme-enhanced
$ go build ./cmd/noticeme
```

## Configuration

```toml
server = "bouncer.myown.server:6667"
username = "johndoe"
password = "hunter2"

highlights = ["johndoe", "john-doe"]
command = "/usr/local/bin/send-me-a-notification"

# trigger the command on private messages in addition to channel highlights
privmsg = true
```

`command` is executed whenever a highlight or (if enabled) a private message is detected. The five arguments described above are passed to the script.

Example notify script using curl to POST to an ntfy topic:

```sh
#!/bin/sh
# $1 = formatted message, $2 = network, $3 = channel, $4 = author, $5 = text
curl -s -d "$1" https://ntfy.sh/your-topic
```

## Docker

A pre-built image is available at `ghcr.io/unclamped/noticeme-docker:latest`, maintained in the companion [noticeme-docker](https://github.com/unclamped/noticeme-docker) repository. That repository also provides a ready-to-use `docker-compose.yml`.

To build and run directly from this repo:

```sh
docker build -t noticeme-enhanced .
docker run -v /path/to/config:/etc/noticeme noticeme-enhanced
```

Or with Compose using the pre-built image:

```yaml
services:
  noticeme:
    image: ghcr.io/unclamped/noticeme-docker:latest
    restart: unless-stopped
    volumes:
      - ./config:/etc/noticeme
```

Place your `config.toml` inside the mounted directory. The container looks for it at `/etc/noticeme/config.toml`.

## Upstream

Original source: https://git.sixfoisneuf.fr/noticeme
