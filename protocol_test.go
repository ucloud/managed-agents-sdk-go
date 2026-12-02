package managedagents_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	sdk "github.com/ucloud/managed-agents-sdk-go"
	api "github.com/ucloud/managed-agents-sdk-go/api"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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
