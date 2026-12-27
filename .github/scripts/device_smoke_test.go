package SdkWhatsappWebMultiDevice

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestReleaseDeviceKeyRotation(t *testing.T) {
	admin := context.WithValue(context.Background(), ContextBasicAuth, BasicAuth{UserName: "admin", Password: "test"})
	for _, replace := range []bool{false, true} {
		cfg := NewConfiguration()
		cfg.HTTPClient = &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
			if r.Method != "POST" || r.URL.RequestURI() != "/devices/desk/api-key/rotate" {
				t.Fatalf("unexpected rotation request: %s %s", r.Method, r.URL)
			}
			if user, _, ok := r.BasicAuth(); !ok || user != "admin" {
				t.Fatal("expected administrator credentials")
			}
			var body []byte
			if r.Body != nil {
				var err error
				body, err = io.ReadAll(r.Body)
				if err != nil {
					t.Fatal(err)
				}
			}
			if replace && strings.TrimSpace(string(body)) != `{"scopes":["whatsapp:read"]}` {
				t.Fatalf("unexpected replacement body %q", body)
			}
			if !replace && len(body) != 0 {
				t.Fatalf("keeping scopes requires an empty body, got %q", body)
			}
			const response = `{"code":"SUCCESS","message":"Updated","results":{"device_id":"desk","api_key":"test","scopes":["whatsapp:read"]}}`
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(response))}, nil
		})}
		request := NewAPIClient(cfg).DeviceAPI.RotateDeviceApiKey(admin, "desk")
		if replace {
			request = request.DeviceApiKeyRequest(*NewDeviceApiKeyRequest([]string{"whatsapp:read"}))
		}
		if _, _, err := request.Execute(); err != nil {
			t.Fatal(err)
		}
	}
}
