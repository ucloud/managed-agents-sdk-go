# Managed Agents Go SDK

Generated preview **v1.0.0-alpha.8**. Breaking redesign; no old root model aliases.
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

## Long Sessions

`Follow` remembers event IDs to remove duplicates. The limit is `DefaultMaxSeen` (100,000) distinct events in one
`Follow` call, counting history, live events and reconnects together; `WithMaxSeen(n)` changes it. Repeated IDs and
`processed_at` updates do not count again. Only the ID and whether `processed_at` was set are kept, about 10 MB
for 100,000 events; a larger limit uses proportionally more.

The first event beyond the limit is not delivered. `Follow` yields an `*EventMergeLimitError` (`SessionID`, `MaxSeen`,
`LastEventID`), closes the stream and does not reconnect; it never drops old IDs. Use `errors.As` to tell this error
from a lost connection, an `*api.StreamProtocolError` or a cancelled context.

The API cannot resume from an event ID, so `LastEventID` is for diagnosis and is not a resume position. To recover,
call `Follow` again with a larger limit. It reads the history from the start, so skip what you already handled:

```go
package main

import (
    "context"
    "errors"
    "fmt"
    "log"
    sdk "github.com/ucloud/managed-agents-sdk-go"
)

// An event is delivered again once it is processed.
type eventKey struct {
    id        string
    processed bool
}

func follow(ctx context.Context, client *sdk.Client, session string) error {
    handled := map[eventKey]bool{}
    maxSeen := sdk.DefaultMaxSeen
    for {
        var limit *sdk.EventMergeLimitError
        for event, err := range client.Follow(ctx, session, 2, sdk.WithMaxSeen(maxSeen)) {
            if errors.As(err, &limit) {
                break
            }
            if err != nil {
                return err
            }
            item := event.GetActualInstance().(interface {
                GetId() string
                GetProcessedAt() string
            })
            key := eventKey{item.GetId(), item.GetProcessedAt() != ""}
            if !handled[key] {
                fmt.Println(key.id, key.processed)
                handled[key] = true
            }
        }
        if limit == nil {
            return nil
        }
        maxSeen = limit.MaxSeen * 2
    }
}

func main() {
    client, err := sdk.NewClient("", "")
    if err != nil { log.Fatal(err) }
    defer client.Close()
    log.Print(follow(context.Background(), client, "session-id"))
}
```

## Configuration

Set MANAGED_AGENTS_CA_FILE or WithCAFile for a private CA. TLS verification remains enabled;
redirects never forward the key. No token-level deltas or automatic tool execution/approval.
This preview is not tagged for release yet. See AGENTS.md and SOURCE-MANIFEST.json.
