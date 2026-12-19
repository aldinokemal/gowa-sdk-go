package SdkWhatsappWebMultiDevice

import (
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestChatLabelsAndMute(t *testing.T) {
	ctx := context.Background()
	const jid = "12025550101@s.whatsapp.net"
	request := func(method, path string, body map[string]any, response string) *ChatAPIService {
		cfg := NewConfiguration()
		cfg.HTTPClient = &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
			if r.Method != method || r.URL.Path != path || r.Header.Get("X-Device-Id") != "desk" {
				t.Fatalf("unexpected request %s %s for %q", r.Method, r.URL, r.Header.Get("X-Device-Id"))
			}
			if body != nil {
				var got map[string]any
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil || !maps.Equal(got, body) {
					t.Fatalf("%s body %v, want %v, error %v", path, got, body, err)
				}
			}
			return &http.Response{
				Request: r, StatusCode: 200,
				Header: http.Header{"Content-Type": {"application/json"}},
				Body:   io.NopCloser(strings.NewReader(response)),
			}, nil
		})}
		return NewAPIClient(cfg).ChatAPI
	}

	// A label filter does not opt the client into the extra response field.
	api := request("GET", "/chats", nil, `{"results":{"data":[{"jid":"123"}],"pagination":{"limit":25,"offset":0,"total":1}}}`)
	_, resp, err := api.ListChats(ctx).XDeviceId("desk").LabelId("7").Execute()
	if err != nil {
		t.Fatal(err)
	}
	if q := resp.Request.URL.Query(); q.Has("include_labels") || q.Get("label_id") != "7" {
		t.Fatalf("unexpected chat filters: %v", q)
	}

	api = request("GET", "/chats", nil, `{"results":{"data":[{"jid":"123","labels":["7"]}],"pagination":{"limit":25,"offset":0,"total":1}}}`)
	chats, resp, err := api.ListChats(ctx).XDeviceId("desk").IncludeLabels(true).Execute()
	if err != nil || len(chats.Results.GetData()) != 1 {
		t.Fatalf("list chats: %v, error %v", chats, err)
	}
	checkLabels := func(resp *http.Response, labels []string) {
		t.Helper()
		if resp.Request.URL.Query().Get("include_labels") != "true" || !slices.Equal(labels, []string{"7"}) {
			t.Fatalf("%s returned labels %v", resp.Request.URL, labels)
		}
	}
	checkLabels(resp, chats.Results.Data[0].Labels)

	api = request("GET", "/chat/"+jid+"/messages", nil, `{"results":{"data":[],"chat_info":{"labels":["7"]},"pagination":{"limit":25,"offset":0,"total":0}}}`)
	messages, resp, err := api.GetChatMessages(ctx, jid).XDeviceId("desk").IncludeLabels(true).Execute()
	if err != nil || messages.Results == nil {
		t.Fatalf("get messages: %v, error %v", messages, err)
	}
	checkLabels(resp, messages.Results.ChatInfo.Labels)

	// Renaming must preserve the existing color. Explicit zero still changes it.
	api = request("PATCH", "/labels/7", map[string]any{"name": "Paid"}, "{}")
	for _, rename := range []*UpdateLabelRequest{NewUpdateLabelRequest(), NewUpdateLabelRequestWithDefaults()} {
		rename.SetName("Paid")
		if _, _, err := api.UpdateLabel(ctx, "7").XDeviceId("desk").UpdateLabelRequest(*rename).Execute(); err != nil {
			t.Fatal(err)
		}
	}
	recolor := NewUpdateLabelRequest()
	recolor.SetColor(0)
	api = request("PATCH", "/labels/7", map[string]any{"color": float64(0)}, "{}")
	if _, _, err := api.UpdateLabel(ctx, "7").XDeviceId("desk").UpdateLabelRequest(*recolor).Execute(); err != nil {
		t.Fatal(err)
	}
	api = request("POST", "/chat/"+jid+"/mute", map[string]any{"muted": false}, "{}")
	if _, _, err := api.MuteChat(ctx, jid).XDeviceId("desk").MuteChatRequest(*NewMuteChatRequest(false)).Execute(); err != nil {
		t.Fatal(err)
	}
}
