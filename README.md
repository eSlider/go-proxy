# go-proxy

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
