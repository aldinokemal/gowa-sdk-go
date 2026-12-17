package SdkWhatsappWebMultiDevice

import (
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"strings"
	"testing"
)

func TestChannelAndProfileActions(t *testing.T) {
	var info AppInfo200ResponseResults
	const capabilities = `{"newsletter_management":true,"remove_avatar":true}`
	if err := json.Unmarshal([]byte(capabilities), &info); err != nil || !info.GetNewsletterManagement() || !info.GetRemoveAvatar() {
		t.Fatalf("channel and profile capabilities: %v, error %v", info, err)
	}
	ctx := context.Background()
	const id = "120363024512399999@newsletter"
	request := func(method, path string, body map[string]string) *APIClient {
		cfg := NewConfiguration()
		cfg.HTTPClient = &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
			if r.Method != method || r.URL.RequestURI() != path || r.Header.Get("X-Device-Id") != "desk" {
				t.Fatalf("unexpected request %s %s for %q", r.Method, r.URL, r.Header.Get("X-Device-Id"))
			}
			var got map[string]string
			if body != nil {
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil || !maps.Equal(got, body) {
					t.Fatalf("%s body %v, error %v", path, got, err)
				}
			} else if r.Body != nil && r.Body != http.NoBody {
				t.Fatal("unexpected avatar removal body")
			}
			response := `{"code":"SUCCESS"}`
			if path == "/newsletter/create" {
				response = `{"code":"SUCCESS","results":{"id":"120363024512399999@newsletter","thread_metadata":{"name":{"text":"News"},"picture":null,"preview":{"hash":"AQI="}}}}`
			}
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(response))}, nil
		})}
		return NewAPIClient(cfg)
	}

	client := request("POST", "/newsletter/create", map[string]string{"name": "News", "description": "Daily"})
	create := NewCreateNewsletterRequest("News")
	create.SetDescription("Daily")
	created, _, err := client.NewsletterAPI.CreateNewsletter(ctx).XDeviceId("desk").CreateNewsletterRequest(*create).Execute()
	if err != nil || created == nil || created.Results.GetId() != id || created.Results.ThreadMetadata == nil || created.Results.ThreadMetadata.Name.GetText() != "News" {
		t.Fatalf("created newsletter: %v, error %v", created, err)
	}
	channel := *NewFollowNewsletterRequest(id)
	body := map[string]string{"newsletter_id": id}
	client = request("POST", "/newsletter/mute", body)
	if _, _, err := client.NewsletterAPI.MuteNewsletter(ctx).XDeviceId("desk").FollowNewsletterRequest(channel).Execute(); err != nil {
		t.Fatal(err)
	}
	client = request("POST", "/newsletter/unmute", body)
	if _, _, err := client.NewsletterAPI.UnmuteNewsletter(ctx).XDeviceId("desk").FollowNewsletterRequest(channel).Execute(); err != nil {
		t.Fatal(err)
	}
	client = request("DELETE", "/user/avatar", nil)
	if _, _, err := client.UserAPI.UserRemoveAvatar(ctx).XDeviceId("desk").Execute(); err != nil {
		t.Fatal(err)
	}
}
