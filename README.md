# DomainTrips Go client

[![Go Reference](https://pkg.go.dev/badge/github.com/DomainTrips/domaintrips-go.svg)](https://pkg.go.dev/github.com/DomainTrips/domaintrips-go)

Official Go client for the [DomainTrips API](https://domaintrips.com/docs): digital infrastructure intelligence for WHOIS, DNS, SSL, email, security and SEO checks on any domain, URL or IP. Graded checks return a score, a letter grade and findings with plain fixes.

No dependencies beyond the Go standard library.

## Install

```bash
go get github.com/DomainTrips/domaintrips-go
```

## Quick start

Create a free API key at https://domaintrips.com/api-keys.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	domaintrips "github.com/DomainTrips/domaintrips-go"
)

func main() {
	client := domaintrips.New(os.Getenv("DOMAINTRIPS_API_KEY"))

	res, err := client.WhoisLookup(context.Background(), "github.com")
	if err != nil {
		log.Fatal(err)
	}

	var whois struct {
		Registrar struct {
			Name string `json:"name"`
		} `json:"registrar"`
		Dates struct {
			Expires string `json:"expires"`
		} `json:"dates"`
	}
	if err := res.Decode(&whois); err != nil {
		log.Fatal(err)
	}
	fmt.Println(whois.Registrar.Name, "expires", whois.Dates.Expires)
}
```

## Any tool

`Call` runs any DomainTrips tool by its name, with the same input as the REST API:

```go
res, err := client.Call(ctx, "security-headers", map[string]string{"url": "https://github.com"})
```

Shortcuts are included for `WhoisLookup`, `DNSLookup`, `SSLChecker` and `IPLookup`. Every tool, its input and its live price are listed in the [API docs](https://domaintrips.com/docs) and the [unit list](https://api.domaintrips.com/v1/market/catalog).

## Results

| Field | Meaning |
|---|---|
| `Data` | The tool's answer as raw JSON. Read it with `res.Decode(&v)`. |
| `Cached` | Whether the answer came from a short cache. |
| `Credits` | Credits charged and your remaining balance. |
| `RequestID` | Quote it when you contact support. |

## Errors

Any answer other than HTTP 200 returns a `*domaintrips.Error` with the status, an error code, a message and, after a rate limit, how long to wait. Failed calls are never charged.

```go
var apiErr *domaintrips.Error
if errors.As(err, &apiErr) && apiErr.RetryAfter > 0 {
	time.Sleep(apiErr.RetryAfter)
}
```

## Options

```go
client := domaintrips.New(key,
	domaintrips.WithUserAgent("my-app/1.0"),
	domaintrips.WithHTTPClient(&http.Client{Timeout: 60 * time.Second}),
)
```

## Monitoring

The same API key also gives you domain and website monitoring through the DomainTrips API: domain and SSL expiry reminders, uptime checks, alerts and webhooks. See https://domaintrips.com/docs.

## Links

- Website: https://domaintrips.com
- API docs: https://domaintrips.com/docs
- MCP server for AI assistants: https://github.com/DomainTrips/domaintrips-mcp
- Support: support@domaintrips.com

## License

MIT
