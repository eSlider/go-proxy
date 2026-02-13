# go-proxy

[![Go Reference](https://pkg.go.dev/badge/github.com/eslider/go-proxy.svg)](https://pkg.go.dev/github.com/eslider/go-proxy)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8.svg)](https://go.dev)
[![Latest Release](https://img.shields.io/github/v/tag/eSlider/go-proxy?sort=semver&label=release)](https://github.com/eSlider/go-proxy/releases)
[![GitHub Stars](https://img.shields.io/github/stars/eSlider/go-proxy?style=social)](https://github.com/eSlider/go-proxy/stargazers)

Go library for fetching free HTTP, SOCKS4, and SOCKS5 proxy lists from the [ProxyScrape](https://proxyscrape.com) API with automatic gzip decompression.

## Installation

```bash
go get github.com/eslider/go-proxy
```

## Quick Start

```go
proxies, _ := proxy.Fetch()
fmt.Printf("Found %d proxies\n", proxies.Len())

list, _ := proxies.List()
for _, p := range list {
    fmt.Printf("%s (country: %s, uptime: %.1f%%)\n", p.Address(), p.Country, p.Uptime)
}
```

## API

| Function / Method | Description |
|---|---|
| `Fetch()` | Fetch proxy list from ProxyScrape API |
| `Proxies.Len()` | Total proxy count (HTTP + SOCKS4 + SOCKS5) |
| `Proxies.List()` | All HTTP proxies as `[]*Proxy` |
| `Proxy.Address()` | Returns `host:port` string |

## License

[MIT](LICENSE)
