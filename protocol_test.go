package managedagents_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	sdk "github.com/ucloud/managed-agents-sdk-go"
	api "github.com/ucloud/managed-agents-sdk-go/api"
	"io"
	"iter"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const event = `{"id":"evt_1","type":"agent.message","processed_at":null,"input_event_id":"in_1","content":[{"type":"text","text":"你好"}]}`

func frame(value string) string { return "data: " + value + "\n\n" }

type oneByte struct{ io.Reader }

func (r oneByte) Read(p []byte) (int, error) { return r.Reader.Read(p[:1]) }
func TestDecoder(t *testing.T) {
	for _, ending := range []string{"\n", "\r", "\r\n"} {
		raw := "\xef\xbb\xbf:heartbeat" + ending + "id: evt_1" + ending + "event: agent.message" + ending + "data: " + strings.ReplaceAll(event, ",", ","+ending+"data: ") + ending + ending
		s := api.NewEventStream(io.NopCloser(oneByte{strings.NewReader(raw)}))
		if !s.Next() {
			t.Fatal(s.Err())
		}
		value := s.Event()
		if value.GetActualInstance() == nil {
			t.Fatal("untyped event")
		}
		if s.Next() || s.Err() != nil {
			t.Fatal(s.Err())
		}
		s.Close()
	}
}
func TestCloseStopsBufferedDelivery(t *testing.T) {
	s := api.NewEventStream(io.NopCloser(strings.NewReader(frame(event) + frame(event))))
	if !s.Next() {
		t.Fatal(s.Err())
	}
	s.Close()
	s.Close()
	if s.Next() {
		t.Fatal("delivered after close")
	}
}
func TestInvalidFrames(t *testing.T) {
	for _, raw := range []string{"data: {}\n", "data: {}", "data: \xff\n\n", "data: nope\n\n", frame(strings.Replace(event, "agent.message", "agent.future", 1)), "data: " + strings.Repeat("x", (1<<20)+1) + "\n\n"} {
		s := api.NewEventStream(io.NopCloser(strings.NewReader(raw)))
		if s.Next() || s.Err() == nil {
			t.Fatalf("invalid frame accepted: %.60s", raw)
		}
	}
}
func newClient(t *testing.T, handler http.HandlerFunc) (*sdk.Client, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	c, err := sdk.NewClient(server.URL, "test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	return c, server
}
func TestFirstEventAndCancellation(t *testing.T) {
	closed := make(chan struct{})
	c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, frame(event))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(closed)
	})
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	s, err := c.Stream(ctx, "s")
	if err != nil {
		t.Fatal(err)
	}
	if !s.Next() {
		t.Fatal(s.Err())
	}
	cancel()
	s.Next()
	s.Close()
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("connection not cancelled")
	}
}
func TestClientCloseReleasesActiveStreams(t *testing.T) {
	closed := make(chan struct{})
	c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(closed)
	})
	s, err := c.Stream(context.Background(), "s")
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	s.Close()
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("Client.Close left connection active")
	}
}
func TestWrongMediaAndAPIError(t *testing.T) {
	c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, event)
	})
	if s, err := c.Stream(context.Background(), "s"); err == nil {
		s.Close()
		t.Fatal("accepted JSON as SSE")
	}
	c, _ = newClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503); io.WriteString(w, "unavailable") })
	if _, err := c.Stream(context.Background(), "s"); err == nil {
		t.Fatal("503 accepted")
	}
}
func TestStreamFirstMergeAndReconnect(t *testing.T) {
	var order []string
	c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/stream") {
			order = append(order, "stream")
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, frame(event)+frame(strings.Replace(event, "null", `"2026-11-30T00:00:00Z"`, 1)))
		} else {
			order = append(order, "history")
			io.WriteString(w, `{"data":[`+event+`],"next_page":null}`)
		}
	})
	count := 0
	errs := 0
	for _, err := range c.Follow(context.Background(), "s", 1) {
		if err != nil {
			errs++
		} else {
			count++
		}
	}
	if count != 2 || errs != 1 || strings.Join(order, ",") != "stream,history,stream,history" {
		t.Fatalf("%d %d %v", count, errs, order)
	}
}

// numbered returns the JSON of events e<from> to e<to-1>, not yet processed.
func numbered(from, to int) []string {
	out := make([]string, 0, to-from)
	for i := from; i < to; i++ {
		out = append(out, strings.Replace(event, "evt_1", fmt.Sprintf("e%d", i), 1))
	}
	return out
}

// followClient serves the given history and live events; every stream ends after its last live event.
func followClient(t *testing.T, history, live []string) *sdk.Client {
	c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/stream") {
			w.Header().Set("Content-Type", "text/event-stream")
			for _, value := range live {
				io.WriteString(w, frame(value))
			}
		} else {
			io.WriteString(w, `{"data":[`+strings.Join(history, ",")+`],"next_page":null}`)
		}
	})
	return c
}

// collect returns the delivered event IDs, with "+" after the ID of a processed event, and the final error.
func collect(t *testing.T, events iter.Seq2[api.SessionEvent, error]) (ids []string, last error) {
	t.Helper()
	for item, err := range events {
		if last != nil {
			t.Fatal("iteration continued after an error")
		}
		if err != nil {
			if item.GetActualInstance() != nil {
				t.Error("an error came with an event")
			}
			last = err
			continue
		}
		message := item.GetActualInstance().(interface {
			GetId() string
			GetProcessedAt() string
		})
		id := message.GetId()
		if message.GetProcessedAt() != "" {
			id += "+"
		}
		ids = append(ids, id)
	}
	return ids, last
}

// checkNumbered fails unless ids are exactly e0 to e<count-1>.
func checkNumbered(t *testing.T, ids []string, count int) {
	t.Helper()
	if len(ids) != count {
		t.Fatalf("delivered %d events, want %d", len(ids), count)
	}
	for i, id := range ids {
		if id != fmt.Sprintf("e%d", i) {
			t.Fatalf("event %d is %s", i, id)
		}
	}
}
func TestFollowDefaultLimitAllowsLongSessions(t *testing.T) {
	all := numbered(0, 10001)
	for name, split := range map[string]int{"history": len(all), "live": 0} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ids, err := collect(t, followClient(t, all[:split], all[split:]).Follow(context.Background(), "s", 0))
			if err == nil || err.Error() != "SSE connection ended" {
				t.Errorf("want the end of the stream, got: %v", err)
			}
			checkNumbered(t, ids, len(all))
		})
	}
}
func TestFollowExplicitLimitBoundary(t *testing.T) {
	const limit = 10000
	all := numbered(0, limit+1)
	// The first `history` events come from history, the others from the live stream.
	for _, x := range []struct{ count, history int }{
		{limit - 1, limit / 2}, {limit, limit / 2}, {limit + 1, limit + 1}, {limit + 1, 0},
	} {
		t.Run(fmt.Sprintf("%d events, %d from history", x.count, x.history), func(t *testing.T) {
			t.Parallel()
			c := followClient(t, all[:x.history], all[x.history:x.count])
			ids, err := collect(t, c.Follow(context.Background(), "s", 0, sdk.WithMaxSeen(limit)))
			checkNumbered(t, ids, min(x.count, limit))
			var exceeded *sdk.EventMergeLimitError
			if x.count <= limit {
				if err == nil || err.Error() != "SSE connection ended" {
					t.Fatalf("want the end of the stream, got: %v", err)
				}
			} else if !errors.As(err, &exceeded) {
				t.Fatalf("want the limit error, got: %v", err)
			} else if *exceeded != (sdk.EventMergeLimitError{SessionID: "s", MaxSeen: limit, LastEventID: "e9999"}) {
				t.Fatalf("%+v", *exceeded)
			}
		})
	}
}
func processed(value string) string {
	return strings.Replace(value, `"processed_at":null`, `"processed_at":"2026-11-30T00:00:00Z"`, 1)
}
func TestFollowLimitCountsDistinctEvents(t *testing.T) {
	e := numbered(0, 4)
	// Both connections serve the same events, so reconnecting must not count them again.
	c := followClient(t, []string{e[0], e[0], e[1]}, []string{e[1], processed(e[0]), processed(e[0]), e[0], e[2], processed(e[2])})
	ids, err := collect(t, c.Follow(context.Background(), "s", 1, sdk.WithMaxSeen(3)))
	if strings.Join(ids, ",") != "e0,e1,e0+,e2,e2+" || err == nil || err.Error() != "SSE connection ended" {
		t.Fatal(ids, err)
	}
	// LastEventID is the last delivery, here an update of an older event.
	c = followClient(t, e[:3], []string{processed(e[0]), e[1], e[3]})
	ids, err = collect(t, c.Follow(context.Background(), "s", 1, sdk.WithMaxSeen(3)))
	var exceeded *sdk.EventMergeLimitError
	if strings.Join(ids, ",") != "e0,e1,e2,e0+" || !errors.As(err, &exceeded) || exceeded.LastEventID != "e0" {
		t.Fatal(ids, err)
	}
}
func TestFollowLimitClosesStreamWithoutReconnect(t *testing.T) {
	e := numbered(0, 4)
	for name, split := range map[string]int{"history": 4, "live": 1} {
		t.Run(name, func(t *testing.T) {
			var streams atomic.Int32
			closed := make(chan struct{}, 4)
			c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
				if !strings.HasSuffix(r.URL.Path, "/stream") {
					io.WriteString(w, `{"data":[`+strings.Join(e[:split], ",")+`],"next_page":null}`)
					return
				}
				streams.Add(1)
				w.Header().Set("Content-Type", "text/event-stream")
				for _, value := range e[split:] {
					io.WriteString(w, frame(value))
				}
				w.(http.Flusher).Flush()
				<-r.Context().Done()
				closed <- struct{}{}
			})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			ids, err := collect(t, c.Follow(ctx, "s", 3, sdk.WithMaxSeen(3)))
			checkNumbered(t, ids, 3)
			var exceeded *sdk.EventMergeLimitError
			if !errors.As(err, &exceeded) {
				t.Fatal(err)
			}
			for _, part := range []string{"more than 3 ", "WithMaxSeen", "from the start"} {
				if !strings.HasPrefix(err.Error(), "event merge limit exceeded") || !strings.Contains(err.Error(), part) {
					t.Fatalf("message without %q: %v", part, err)
				}
			}
			select {
			case <-closed:
			case <-time.After(5 * time.Second):
				t.Fatal("stream left open")
			}
			if streams.Load() != 1 {
				t.Fatalf("opened %d streams", streams.Load())
			}
		})
	}
}
func TestFollowLimitErrorIsDistinct(t *testing.T) {
	var exceeded *sdk.EventMergeLimitError
	var protocol *api.StreamProtocolError
	e := numbered(0, 2)
	_, err := collect(t, followClient(t, e, nil).Follow(context.Background(), "s", 0, sdk.WithMaxSeen(1)))
	if !errors.As(err, &exceeded) || errors.As(err, &protocol) || errors.Is(err, context.Canceled) {
		t.Fatalf("limit: %v", err)
	}
	_, err = collect(t, followClient(t, e, nil).Follow(context.Background(), "s", 0))
	if err == nil || errors.As(err, &exceeded) {
		t.Fatalf("lost connection: %v", err)
	}
	_, err = collect(t, followClient(t, e, []string{"nope"}).Follow(context.Background(), "s", 0))
	if !errors.As(err, &protocol) || errors.As(err, &exceeded) {
		t.Fatalf("malformed event: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for _, err = range followClient(t, e, nil).Follow(ctx, "s", 3) {
		cancel()
	}
	if !errors.Is(err, context.Canceled) || errors.As(err, &exceeded) {
		t.Fatalf("cancelled: %v", err)
	}
}
func TestFollowRejectsInvalidLimitsWithoutRequests(t *testing.T) {
	var requests atomic.Int32
	c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) { requests.Add(1) })
	for _, events := range []iter.Seq2[api.SessionEvent, error]{
		c.Follow(context.Background(), "s", 0, sdk.WithMaxSeen(0)),
		c.Follow(context.Background(), "s", 0, sdk.WithMaxSeen(-1)),
		c.Follow(context.Background(), "s", -1),
	} {
		ids, err := collect(t, events)
		var exceeded *sdk.EventMergeLimitError
		if len(ids) != 0 || err == nil || errors.As(err, &exceeded) {
			t.Fatal(ids, err)
		}
	}
	if requests.Load() != 0 {
		t.Fatalf("sent %d requests", requests.Load())
	}
}

// The recovery described in README.md: follow again with a larger limit and skip handled (ID, processed) pairs.
func TestFollowRecoversWithLargerLimit(t *testing.T) {
	e := numbered(0, 9)
	c := followClient(t, e[:5], append([]string{processed(e[0])}, e[5:]...))
	var got []string
	handled := map[string]bool{}
	calls := 0
	for maxSeen := 2; ; calls++ {
		ids, err := collect(t, c.Follow(context.Background(), "s", 0, sdk.WithMaxSeen(maxSeen)))
		for _, id := range ids {
			if !handled[id] {
				handled[id] = true
				got = append(got, id)
			}
		}
		var exceeded *sdk.EventMergeLimitError
		if !errors.As(err, &exceeded) {
			break
		}
		maxSeen = exceeded.MaxSeen * 2
	}
	if strings.Join(got, ",") != "e0,e1,e2,e3,e4,e0+,e5,e6,e7,e8" || calls != 3 {
		t.Fatal(got, calls)
	}
}
func TestMalformedStreamDoesNotReconnect(t *testing.T) {
	streams := 0
	c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/stream") {
			streams++
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "data: nope\n\n")
		} else {
			io.WriteString(w, `{"data":[],"next_page":null}`)
		}
	})
	for range c.Follow(context.Background(), "s", 2) {
	}
	if streams != 1 {
		t.Fatalf("replayed malformed stream %d times", streams)
	}
}
func TestCursorLoopAndEarlyStop(t *testing.T) {
	c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"data":[`+event+`],"next_page":"same"}`)
	})
	count := 0
	errs := 0
	for _, err := range c.Events(context.Background(), "s") {
		if err != nil {
			errs++
		} else {
			count++
		}
	}
	if count != 2 || errs != 1 {
		t.Fatalf("%d %d", count, errs)
	}
	for range c.Events(context.Background(), "s") {
		break
	}
}
func TestTurnSubmissionAndWait(t *testing.T) {
	var writes []string
	c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			if r.Header.Get("x-api-key") != "test" {
				t.Error("missing key")
			}
			var body struct {
				Events []struct {
					Type string `json:"type"`
				} `json:"events"`
			}
			json.NewDecoder(r.Body).Decode(&body)
			writes = append(writes, body.Events[0].Type)
			io.WriteString(w, `{"data":[`+strings.Replace(event, "agent.message", "user.message", 1)+`]}`)
		} else {
			io.WriteString(w, `{"input_event_id":"evt_1","status":"requires_action","answer":null,"response_event_id":null,"error":null,"pending_actions":[]}`)
		}
	})
	ctx := context.Background()
	turn, err := c.StartTurn(ctx, "s", "hello", "once")
	if err != nil {
		t.Fatal(err)
	}
	result, err := turn.Wait(ctx)
	if err != nil || result.Status != "requires_action" {
		t.Fatal(result, err)
	}
	if err = turn.Confirm(ctx, "call", "allow", ""); err != nil {
		t.Fatal(err)
	}
	if err = turn.SubmitFunctionResult(ctx, "call", "ok", false, ""); err != nil {
		t.Fatal(err)
	}
	if err = turn.Interrupt(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if strings.Join(writes, ",") != "user.message,user.tool_confirmation,user.custom_tool_result,user.interrupt" {
		t.Fatal(writes)
	}
	if err = turn.Confirm(ctx, "call", "auto", ""); err == nil {
		t.Fatal("invalid confirmation")
	}
}
func TestDownload(t *testing.T) {
	c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "binary") })
	var target bytes.Buffer
	if err := c.DownloadFile(context.Background(), "f", &target); err != nil || target.String() != "binary" {
		t.Fatal(err, target.String())
	}
}

func TestModelsRemainTolerantAndRequired(t *testing.T) {
	var env api.ResponseEnvironment
	good := `{"id":"env_1","name":"e","config":{"type":"cloud","added_later":1},"is_base":true,"created_by":null,"session_count":2,"available":true,"unavailable_reason":null,"archived_at":null,"created_at":"2026-11-25T00:00:00Z","updated_at":"2026-11-25T00:00:00Z","added_later":"x"}`
	if err := json.Unmarshal([]byte(good), &env); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"name":"no id","added_later":1}`), &env); err == nil {
		t.Fatal("missing required fields accepted")
	}
	var null api.NullOnly
	if json.Unmarshal([]byte("null"), &null) != nil {
		t.Fatal("null rejected")
	}
	if json.Unmarshal([]byte("1"), &null) == nil {
		t.Fatal("nonnull accepted")
	}
}

func TestPrivateCAAndRejectInvalidCertificates(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":[]}`)
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "ca.pem")
	os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600)
	c, err := sdk.NewClient(server.URL, "test", sdk.WithCAFile(path))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, _, err = c.API.ModelsAPI.ListModels(context.Background()).Execute(); err != nil {
		t.Fatal(err)
	}
	bad, err := sdk.NewClient(server.URL, "test")
	if err != nil {
		t.Fatal(err)
	}
	defer bad.Close()
	if _, _, err = bad.API.ModelsAPI.ListModels(context.Background()).Execute(); err == nil {
		t.Fatal("untrusted certificate accepted")
	}
	if _, err = sdk.NewClient(server.URL, "test", sdk.WithCAFile(path+"missing")); err == nil {
		t.Fatal("missing CA accepted")
	}
	os.WriteFile(path, []byte("invalid"), 0600)
	if _, err = sdk.NewClient(server.URL, "test", sdk.WithCAFile(path)); err == nil {
		t.Fatal("invalid CA accepted")
	}
}
func TestUploadParts(t *testing.T) {
	data := []byte("0123456789")
	digest := sha256.Sum256(data)
	sum := hex.EncodeToString(digest[:])
	var parts []byte
	c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/v1/uploads":
			var declared map[string]interface{}
			json.NewDecoder(r.Body).Decode(&declared)
			if declared["sha256"] != sum || declared["size_bytes"] != float64(10) {
				t.Error(declared)
			}
			json.NewEncoder(w).Encode(map[string]interface{}{"id": "up", "type": "upload", "filename": "f", "mime_type": "application/octet-stream", "size_bytes": 10, "sha256": sum, "part_size": 4, "part_count": 3, "state": "pending", "parts": []interface{}{}, "file_id": nil, "created_at": "now", "expires_at": "later"})
		case strings.Contains(r.URL.Path, "/parts/"):
			part, _ := io.ReadAll(r.Body)
			hash := sha256.Sum256(part)
			if r.Header.Get("x-part-sha256") != hex.EncodeToString(hash[:]) {
				t.Error("missing part hash")
			}
			parts = append(parts, part...)
			io.WriteString(w, `{}`)
		default:
			json.NewEncoder(w).Encode(map[string]interface{}{"id": "f", "type": "file", "filename": "f", "mime_type": "application/octet-stream", "size_bytes": 10, "sha256": sum, "created_at": "now", "session_id": nil, "expires_at": nil, "input_event_id": nil, "own_key": true, "origin": "upload", "downloadable": true, "created_by": "u"})
		}
	})
	path := filepath.Join(t.TempDir(), "f")
	os.WriteFile(path, data, 0600)
	result, err := c.UploadFile(context.Background(), path)
	if err != nil || result.Id != "f" || !bytes.Equal(data, parts) {
		t.Fatal(result, err, string(parts))
	}
	if _, err = c.UploadFile(context.Background(), path+"missing"); err == nil {
		t.Fatal("missing file accepted")
	}
}
func TestNoRedirectOrKeylessWriteReplay(t *testing.T) {
	writes := 0
	received := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { received++ }))
	defer target.Close()
	c, _ := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		writes++
		if r.Method == "POST" {
			w.WriteHeader(503)
		} else {
			http.Redirect(w, r, target.URL, http.StatusFound)
		}
	})
	if _, err := c.StartTurn(context.Background(), "s", "hello", ""); err == nil {
		t.Fatal("503 accepted")
	}
	if writes != 1 {
		t.Fatal("write replayed")
	}
	if _, _, err := c.API.ModelsAPI.ListModels(context.Background()).Execute(); err == nil {
		t.Fatal("redirect accepted")
	}
	if received != 0 {
		t.Fatal("key leaked through redirect")
	}
}

func TestResponsesAcceptFieldsAddedLater(t *testing.T) {
	session := `{"id":"sesn_1","type":"session","status":"idle","stop_reason":{"type":"end_turn","added_later":1},
	  "agent":{"id":"agent_1","version":1},"environment_id":"env_1","title":null,"vault_ids":[],"created_by":"u",
	  "created_at":"2026-11-25T00:00:00Z","updated_at":"2026-11-25T00:00:00Z","expires_at":null,"archived_at":null,"archived_by":null,
	  "resources":[
	    {"id":"res_1","type":"file","file_id":"file_1","mount_path":"/mnt/session/uploads/a.csv","created_at":"2026-11-25T00:00:00Z","updated_at":"2026-11-25T00:00:00Z","added_later":"x"},
	    {"type":"storage","storage_binding_id":"stb_1","sub_prefix":"","mode":"read_only","mount_path":"/mnt/storage","created_at":"2026-11-25T00:00:00Z","added_later":true}],
	  "a_field_added_later":{"nested":[1,2]}}`
	var list api.ResponseSessionList
	if err := json.Unmarshal([]byte(`{"data":[`+session+`],"next_page":null,"total_count":1,"added_later":0}`), &list); err != nil {
		t.Fatalf("session list with unknown fields: %v", err)
	}
	s := list.Data[0]
	if s.Id != "sesn_1" || s.Status != "idle" {
		t.Fatalf("decoded session %+v", s)
	}
	res := s.Resources
	if len(res) != 2 || res[0].ResponseSessionListDataInnerResourcesInnerAnyOf == nil || res[1].ResponseSessionListDataInnerResourcesInnerAnyOf1 == nil {
		t.Fatalf("resources picked the wrong variants: %+v", res)
	}
	if res[0].ResponseSessionListDataInnerResourcesInnerAnyOf.FileId != "file_1" || res[1].ResponseSessionListDataInnerResourcesInnerAnyOf1.StorageBindingId != "stb_1" {
		t.Fatalf("resource fields %+v", res)
	}
	var env api.ResponseEnvironment
	if err := json.Unmarshal([]byte(`{"id":"env_1","name":"e","config":{"type":"cloud","added_later":1},"is_base":true,"created_by":null,"session_count":2,"available":true,"unavailable_reason":null,"archived_at":null,
	  "created_at":"2026-11-25T00:00:00Z","updated_at":"2026-11-25T00:00:00Z","added_later":"x"}`), &env); err != nil {
		t.Fatalf("environment with unknown fields: %v", err)
	}
	// Required fields are still required: tolerance is only for unknown ones.
	if err := json.Unmarshal([]byte(`{"name":"no id","added_later":1}`), &env); err == nil {
		t.Fatal("an environment without its required fields decoded")
	}
}
