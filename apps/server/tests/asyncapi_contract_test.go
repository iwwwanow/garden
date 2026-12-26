package tests_test

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	asyncAPIMetaSchemaPath = "testdata/asyncapi-3.0.0.json"
	asyncAPIOutputPath     = "../../../docs/asyncapi.json"
	asyncAPISchemaURLBase  = "https://garden.local/components/schemas/"
)

func TestAsyncAPIDocumentMatchesMetaSchema(t *testing.T) {
	doc := asyncAPILoadDocument(t)
	meta := asyncAPILoadMetaSchema(t)
	if err := meta.Validate(doc); err != nil {
		t.Fatalf("docs/asyncapi.json does not conform to the pinned AsyncAPI 3.0.0 meta-schema: %v", err)
	}
}

func TestAsyncAPIDocumentContract(t *testing.T) {
	doc := asyncAPILoadDocument(t)

	if got := asyncAPIString(t, doc, "asyncapi"); got != "3.0.0" {
		t.Fatalf("asyncapi = %q, want %q", got, "3.0.0")
	}
	info := asyncAPIMap(t, doc, "info")
	if got := asyncAPIString(t, info, "version"); got != "v1" {
		t.Fatalf("info.version = %q, want %q", got, "v1")
	}

	servers := asyncAPIMap(t, doc, "servers")
	asyncAPIAssertServer(t, servers, "production", "circle.garden.iwwwanow.ru", "wss")
	asyncAPIAssertServer(t, servers, "development", "localhost:8080", "ws")

	channels := asyncAPIMap(t, doc, "channels")
	if len(channels) != 1 {
		t.Fatalf("channels count = %d, want 1", len(channels))
	}
	var channelName string
	var channel map[string]any
	for name, raw := range channels {
		value, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("channel %q is %T, want object", name, raw)
		}
		channelName = name
		channel = value
	}
	if got := asyncAPIString(t, channel, "address"); got != "/api/ws" {
		t.Fatalf("channel %q address = %q, want %q", channelName, got, "/api/ws")
	}

	channelMessages := asyncAPIMap(t, channel, "messages")
	for _, name := range []string{"Auth", "Water", "Snapshot", "Error"} {
		entry := asyncAPIMap(t, channelMessages, name)
		ref := asyncAPIString(t, entry, "$ref")
		if want := "#/components/messages/" + name; ref != want {
			t.Fatalf("channel message %q ref = %q, want %q", name, ref, want)
		}
		asyncAPIAssertRefExists(t, doc, ref)
	}

	operations := asyncAPIMap(t, doc, "operations")
	expectedOperations := []struct {
		name    string
		action  string
		message string
	}{
		{name: "receiveAuth", action: "receive", message: "Auth"},
		{name: "receiveWater", action: "receive", message: "Water"},
		{name: "sendSnapshot", action: "send", message: "Snapshot"},
		{name: "sendError", action: "send", message: "Error"},
	}
	for _, expected := range expectedOperations {
		operation := asyncAPIMap(t, operations, expected.name)
		if got := asyncAPIString(t, operation, "action"); got != expected.action {
			t.Fatalf("operation %q action = %q, want %q", expected.name, got, expected.action)
		}
		channelRef := asyncAPIMap(t, operation, "channel")
		channelRefValue := asyncAPIString(t, channelRef, "$ref")
		if want := "#/channels/" + channelName; channelRefValue != want {
			t.Fatalf("operation %q channel ref = %q, want %q", expected.name, channelRefValue, want)
		}
		asyncAPIAssertRefExists(t, doc, channelRefValue)

		rawMessages, ok := operation["messages"]
		if !ok {
			t.Fatalf("operation %q missing messages", expected.name)
		}
		messageRefs, ok := rawMessages.([]any)
		if !ok || len(messageRefs) != 1 {
			t.Fatalf("operation %q messages = %T, want one reference", expected.name, rawMessages)
		}
		messageRefObj, ok := messageRefs[0].(map[string]any)
		if !ok {
			t.Fatalf("operation %q message ref is %T, want object", expected.name, messageRefs[0])
		}
		messageRef := asyncAPIString(t, messageRefObj, "$ref")
		wantMessageRef := "#/channels/" + channelName + "/messages/" + expected.message
		if messageRef != wantMessageRef {
			t.Fatalf("operation %q message ref = %q, want %q", expected.name, messageRef, wantMessageRef)
		}
		asyncAPIAssertRefExists(t, doc, messageRef)
	}

	components := asyncAPIMap(t, doc, "components")
	componentMessages := asyncAPIMap(t, components, "messages")
	componentSchemas := asyncAPIMap(t, components, "schemas")
	for _, name := range []string{"Auth", "Water", "Snapshot", "Error"} {
		message := asyncAPIMap(t, componentMessages, name)
		payload := asyncAPIMap(t, message, "payload")
		ref := asyncAPIString(t, payload, "$ref")
		const schemaPrefix = "#/components/schemas/"
		if !strings.HasPrefix(ref, schemaPrefix) {
			t.Fatalf("component message %q payload ref = %q, want prefix %q", name, ref, schemaPrefix)
		}
		schemaName := strings.TrimPrefix(ref, schemaPrefix)
		if _, ok := componentSchemas[schemaName]; !ok {
			t.Fatalf("component message %q payload schema %q does not exist", name, schemaName)
		}
		asyncAPIAssertRefExists(t, doc, ref)
	}
}

func TestAsyncAPIPayloadSchemas(t *testing.T) {
	doc := asyncAPILoadDocument(t)
	schemas := asyncAPICompilePayloadSchemas(t, doc)

	validSnapshots := []struct {
		name string
		body string
	}{
		{
			name: "snapshot-dead-and-unwatered",
			body: `{
  "type": "snapshot",
  "revision": 1,
  "owner": "test-user",
  "flowers": [
    {
      "user_flower_id": 10,
      "flower_id": 3,
      "image_path": "/flowers/rose-3.png",
      "day": 5,
      "state": "dead",
      "is_dried": true,
      "dried_at": "2026-12-20T09:00:00Z",
      "last_watered_at": null,
      "total_fd": 12,
      "position_x": -1.5,
      "position_z": 2.25
    },
    {
      "user_flower_id": 11,
      "flower_id": 1,
      "image_path": "/flowers/daisy-1.png",
      "day": 1,
      "state": "unwatered",
      "is_dried": false,
      "dried_at": null,
      "last_watered_at": null,
      "total_fd": 0,
      "position_x": 0,
      "position_z": 0.5
    }
  ]
}`,
		},
		{
			name: "snapshot-watered",
			body: `{
  "type": "snapshot",
  "revision": 2,
  "owner": "test-user",
  "flowers": [
    {
      "user_flower_id": 12,
      "flower_id": 2,
      "image_path": "/flowers/tulip-2.png",
      "day": 2,
      "state": "watered",
      "is_dried": false,
      "dried_at": null,
      "last_watered_at": "2026-12-26T10:15:30Z",
      "total_fd": 4,
      "position_x": 12.75,
      "position_z": -3
    },
    {
      "user_flower_id": 13,
      "flower_id": 4,
      "image_path": "/flowers/lily-4.png",
      "day": 3,
      "state": "unwatered",
      "is_dried": false,
      "dried_at": null,
      "last_watered_at": "2026-12-25T08:00:00+03:00",
      "total_fd": 7,
      "position_x": 4,
      "position_z": 5.5
    }
  ]
}`,
		},
	}
	for _, tc := range validSnapshots {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			instance := asyncAPIParseJSON(t, tc.body)
			if err := schemas["SnapshotPayload"].Validate(instance); err != nil {
				t.Fatalf("expected snapshot instance to be valid: %v", err)
			}
		})
	}

	valid := []struct {
		name   string
		schema string
		body   string
	}{
		{
			name:   "auth",
			schema: "AuthPayload",
			body:   `{"type":"auth","token":"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ0ZXN0LXVzZXIifQ.signature"}`,
		},
		{
			name:   "water",
			schema: "WaterPayload",
			body:   `{"type":"water","user_flower_id":123}`,
		},
		{
			name:   "error",
			schema: "ErrorPayload",
			body:   `{"type":"error","code":"invalid_message","message":"Malformed message"}`,
		},
	}
	for _, tc := range valid {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			instance := asyncAPIParseJSON(t, tc.body)
			if err := schemas[tc.schema].Validate(instance); err != nil {
				t.Fatalf("expected valid %s instance to pass %s: %v", tc.name, tc.schema, err)
			}
		})
	}

	invalid := []struct {
		name   string
		schema string
		body   string
	}{
		{
			name:   "auth-missing-token",
			schema: "AuthPayload",
			body:   `{"type":"auth"}`,
		},
		{
			name:   "auth-wrong-token-type",
			schema: "AuthPayload",
			body:   `{"type":"auth","token":123}`,
		},
		{
			name:   "auth-wrong-type-const",
			schema: "AuthPayload",
			body:   `{"type":"login","token":"jwt"}`,
		},
		{
			name:   "water-missing-flower-id",
			schema: "WaterPayload",
			body:   `{"type":"water"}`,
		},
		{
			name:   "water-flower-id-below-minimum",
			schema: "WaterPayload",
			body:   `{"type":"water","user_flower_id":0}`,
		},
		{
			name:   "water-flower-id-wrong-type",
			schema: "WaterPayload",
			body:   `{"type":"water","user_flower_id":"123"}`,
		},
		{
			name:   "water-wrong-type-const",
			schema: "WaterPayload",
			body:   `{"type":"auth","user_flower_id":1}`,
		},
		{
			name:   "snapshot-missing-flowers",
			schema: "SnapshotPayload",
			body:   `{"type":"snapshot","revision":1,"owner":"test-user"}`,
		},
		{
			name:   "snapshot-negative-revision",
			schema: "SnapshotPayload",
			body:   `{"type":"snapshot","revision":-1,"owner":"test-user","flowers":[]}`,
		},
		{
			name:   "snapshot-missing-owner",
			schema: "SnapshotPayload",
			body:   `{"type":"snapshot","revision":1,"flowers":[]}`,
		},
		{
			name:   "snapshot-bad-state",
			schema: "SnapshotPayload",
			body:   `{"type":"snapshot","revision":1,"owner":"test-user","flowers":[{"user_flower_id":1,"flower_id":1,"image_path":"/flowers/a.png","day":1,"state":"blooming","is_dried":false,"dried_at":null,"last_watered_at":null,"total_fd":0,"position_x":0,"position_z":0}]}`,
		},
		{
			name:   "snapshot-flower-missing-field",
			schema: "SnapshotPayload",
			body:   `{"type":"snapshot","revision":1,"owner":"test-user","flowers":[{"user_flower_id":1,"flower_id":1,"image_path":"/flowers/a.png","day":1,"state":"unwatered","is_dried":false,"dried_at":null,"total_fd":0,"position_x":0,"position_z":0}]}`,
		},
		{
			name:   "snapshot-flower-bad-timestamp-type",
			schema: "SnapshotPayload",
			body:   `{"type":"snapshot","revision":1,"owner":"test-user","flowers":[{"user_flower_id":1,"flower_id":1,"image_path":"/flowers/a.png","day":1,"state":"dead","is_dried":true,"dried_at":123,"last_watered_at":null,"total_fd":0,"position_x":0,"position_z":0}]}`,
		},
		{
			name:   "snapshot-flower-bad-boolean-type",
			schema: "SnapshotPayload",
			body:   `{"type":"snapshot","revision":1,"owner":"test-user","flowers":[{"user_flower_id":1,"flower_id":1,"image_path":"/flowers/a.png","day":1,"state":"unwatered","is_dried":"false","dried_at":null,"last_watered_at":null,"total_fd":0,"position_x":0,"position_z":0}]}`,
		},
		{
			name:   "snapshot-flower-id-zero",
			schema: "SnapshotPayload",
			body:   `{"type":"snapshot","revision":1,"owner":"test-user","flowers":[{"user_flower_id":1,"flower_id":0,"image_path":"/flowers/a.png","day":1,"state":"unwatered","is_dried":false,"dried_at":null,"last_watered_at":null,"total_fd":0,"position_x":0,"position_z":0}]}`,
		},
		{
			name:   "error-missing-message",
			schema: "ErrorPayload",
			body:   `{"type":"error","code":"not_found"}`,
		},
		{
			name:   "error-bad-code",
			schema: "ErrorPayload",
			body:   `{"type":"error","code":"teapot","message":"Unknown error"}`,
		},
		{
			name:   "error-message-wrong-type",
			schema: "ErrorPayload",
			body:   `{"type":"error","code":"not_found","message":42}`,
		},
		{
			name:   "error-wrong-type-const",
			schema: "ErrorPayload",
			body:   `{"type":"snapshot","code":"not_found","message":"Unknown error"}`,
		},
	}
	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			instance := asyncAPIParseJSON(t, tc.body)
			if err := schemas[tc.schema].Validate(instance); err == nil {
				t.Fatalf("expected invalid %s instance to be rejected by %s", tc.name, tc.schema)
			}
		})
	}
}

func asyncAPILoadDocument(t *testing.T) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(asyncAPIOutputPath)
	if err != nil {
		t.Fatalf("read %s: %v", asyncAPIOutputPath, err)
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("parse %s: %v", asyncAPIOutputPath, err)
	}
	doc, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("%s must contain a JSON object, got %T", asyncAPIOutputPath, value)
	}
	return doc
}

func asyncAPILoadMetaSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	raw, err := os.ReadFile(asyncAPIMetaSchemaPath)
	if err != nil {
		t.Fatalf("read pinned AsyncAPI meta-schema: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("parse pinned AsyncAPI meta-schema: %v", err)
	}

	resourceURL := "https://garden.local/meta-schemas/asyncapi-3.0.0.json"
	if meta, ok := doc.(map[string]any); ok {
		if id, ok := meta["$id"].(string); ok {
			if id = strings.TrimSuffix(id, "#"); strings.Contains(id, "://") {
				resourceURL = id
			}
		}
	}

	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(resourceURL, doc); err != nil {
		t.Fatalf("register AsyncAPI meta-schema: %v", err)
	}
	schema, err := compiler.Compile(resourceURL)
	if err != nil {
		t.Fatalf("compile AsyncAPI meta-schema: %v", err)
	}
	return schema
}

func asyncAPICompilePayloadSchemas(t *testing.T, doc map[string]any) map[string]*jsonschema.Schema {
	t.Helper()
	components := asyncAPIMap(t, doc, "components")
	rawSchemas := asyncAPIMap(t, components, "schemas")

	names := make([]string, 0, len(rawSchemas))
	for name := range rawSchemas {
		names = append(names, name)
	}
	sort.Strings(names)

	compiler := jsonschema.NewCompiler()
	for _, name := range names {
		schemaDoc, ok := rawSchemas[name].(map[string]any)
		if !ok {
			t.Fatalf("components.schemas.%s is %T, want object", name, rawSchemas[name])
		}
		if err := compiler.AddResource(asyncAPISchemaURLBase+name, schemaDoc); err != nil {
			t.Fatalf("register schema %s: %v", name, err)
		}
	}

	compiled := make(map[string]*jsonschema.Schema, len(names))
	for _, name := range names {
		schema, err := compiler.Compile(asyncAPISchemaURLBase + name)
		if err != nil {
			t.Fatalf("compile schema %s: %v", name, err)
		}
		compiled[name] = schema
	}

	for _, name := range []string{"AuthPayload", "WaterPayload", "SnapshotPayload", "ErrorPayload"} {
		if _, ok := compiled[name]; !ok {
			t.Fatalf("components.schemas is missing %s", name)
		}
	}
	return compiled
}

func asyncAPIParseJSON(t *testing.T, body string) any {
	t.Helper()
	value, err := jsonschema.UnmarshalJSON(strings.NewReader(body))
	if err != nil {
		t.Fatalf("parse JSON instance: %v", err)
	}
	return value
}

func asyncAPIMap(t *testing.T, parent map[string]any, key string) map[string]any {
	t.Helper()
	raw, ok := parent[key]
	if !ok {
		t.Fatalf("missing field %q", key)
	}
	value, ok := raw.(map[string]any)
	if !ok {
		t.Fatalf("field %q is %T, want object", key, raw)
	}
	return value
}

func asyncAPIString(t *testing.T, parent map[string]any, key string) string {
	t.Helper()
	raw, ok := parent[key]
	if !ok {
		t.Fatalf("missing field %q", key)
	}
	value, ok := raw.(string)
	if !ok {
		t.Fatalf("field %q is %T, want string", key, raw)
	}
	return value
}

func asyncAPIAssertServer(t *testing.T, servers map[string]any, name, host, protocol string) {
	t.Helper()
	server := asyncAPIMap(t, servers, name)
	if got := asyncAPIString(t, server, "host"); got != host {
		t.Fatalf("servers.%s.host = %q, want %q", name, got, host)
	}
	if got := asyncAPIString(t, server, "protocol"); got != protocol {
		t.Fatalf("servers.%s.protocol = %q, want %q", name, got, protocol)
	}
	if got := asyncAPIString(t, server, "pathname"); got != "/api/ws" {
		t.Fatalf("servers.%s.pathname = %q, want %q", name, got, "/api/ws")
	}
}

func asyncAPIAssertRefExists(t *testing.T, doc map[string]any, ref string) {
	t.Helper()
	if _, err := asyncAPIResolveRef(doc, ref); err != nil {
		t.Fatalf("reference %q does not resolve: %v", ref, err)
	}
}

func asyncAPIResolveRef(doc map[string]any, ref string) (any, error) {
	if ref == "#" {
		return doc, nil
	}
	if !strings.HasPrefix(ref, "#/") {
		return nil, fmt.Errorf("unsupported non-local reference %q", ref)
	}
	var current any = doc
	for _, token := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		token = strings.ReplaceAll(token, "~1", "/")
		token = strings.ReplaceAll(token, "~0", "~")
		switch node := current.(type) {
		case map[string]any:
			next, ok := node[token]
			if !ok {
				return nil, fmt.Errorf("missing key %q", token)
			}
			current = next
		case []any:
			index, err := strconv.Atoi(token)
			if err != nil || index < 0 || index >= len(node) {
				return nil, fmt.Errorf("invalid array index %q", token)
			}
			current = node[index]
		default:
			return nil, fmt.Errorf("cannot descend into %T at %q", current, token)
		}
	}
	return current, nil
}
