# Managed Agents Go SDK

Generated preview **v1.0.0-alpha.5**. Breaking redesign; no old root model aliases.
Module: `github.com/ucloud/managed-agents-sdk-go`.

```go
package main

import (
    "context"
    "fmt"
    "log"
    sdk "github.com/ucloud/managed-agents-sdk-go"
)

func main() {
    client, err := sdk.NewClient("", "") // MANAGED_AGENTS_API_URL / MANAGED_AGENTS_API_KEY
    if err != nil { log.Fatal(err) }
    defer client.Close()
    result, _, err := client.API.ModelsAPI.ListModels(context.Background()).Execute()
    if err != nil { log.Fatal(err) }
    fmt.Println(result)
}
```

Root files provide Client, Turn and lifecycle helpers; **api/** contains all generated resources,
request/response models and the SSE runtime. Import it as `api "github.com/ucloud/managed-agents-sdk-go/api"`.

`client.StartTurn(ctx, session, text, idempotencyKey)` returns a Turn. `turn.Wait(ctx)` returns the typed
Turn status, answer and pending actions. `turn.Confirm`, `turn.SubmitFunctionResult`, `turn.Interrupt`
require explicit caller intent. A context timeout stops waiting; it never submits an interrupt.
`client.Stream(ctx, session)` returns Next/Event/Err/Close; the low-level generated StreamEvents operation
also returns an incremental typed stream. Close streams when no longer needed. Client.Close releases active streams.

`client.Follow(ctx, session, reconnects)` explicitly combines stream-first subscription and history with
bounded overlap deduplication; same-ID processed_at updates are delivered. `client.Events(ctx, session)`
pages history with cursor-loop detection. Malformed events are errors and are not retried.
`client.UploadFile` sends SHA-256 checked parts; `client.DownloadFile` streams to io.Writer.
No HTTP request is automatically replayed. Use an idempotency key for supported manual write retries.
For other lists, generated typed API methods expose the contract's pagination parameters.

Set MANAGED_AGENTS_CA_FILE or WithCAFile for a private CA. TLS verification remains enabled;
redirects never forward the key. No token-level deltas or automatic tool execution/approval.
This preview is not tagged for release yet. See AGENTS.md and SOURCE-MANIFEST.json.
