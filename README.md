# TrustRegistry Go SDK

A Go 1.22+ client for Texas Business Verification via `POST /api/v1/verify`. Uses only the Go standard library.

```sh
go get github.com/duffelboylee/trustregistry-go@v0.1.0
```

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/duffelboylee/trustregistry-go"
)

func main() {
    client, err := trustregistry.New(os.Getenv("TR_API_BASE_URL"), os.Getenv("TR_API_KEY"))
    if err != nil {
        log.Fatal(err)
    }
    result, err := client.VerifyBusiness(context.Background(), trustregistry.VerifyRequest{
        Query: "Example LLC", Jurisdiction: "TX", Limit: 5,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("matches=%d request=%s\n", result.Count, result.RequestID)
}
```

Set `TR_API_BASE_URL` to your authorized HTTPS TrustRegistry deployment and keep `TR_API_KEY` in server-side secrets. A successful no-match returns zero results. API failures expose the HTTP status, error code, and request ID through `*trustregistry.APIError`. The SDK does not follow redirects or retry API requests automatically.
