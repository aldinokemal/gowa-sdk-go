package SdkWhatsappWebMultiDevice

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

// An audio file would force multipart encoding and hide the empty-body bug.
func TestVoiceCommandWithoutAudio(t *testing.T) {
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/call/media" || r.Method != "POST" || r.Header.Get("X-Device-Id") != "desk" || r.Header.Get("X-Call-Token") != "media" {
			t.Fatal("unexpected voice request")
		}
		if err := r.ParseMultipartForm(1024); err != nil {
			return nil, err
		}
		if r.FormValue("action") != "start_recording" || r.FormValue("call_id") != "call-1" || r.FormValue("consent") != "true" {
			t.Fatal("lost voice command fields")
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})}
	_, _, err := NewAPIClient(cfg).CallAPI.ControlCallMedia(context.Background()).XDeviceId("desk").XCallToken("media").CallId("call-1").Action("start_recording").Consent(true).Execute()
	if err != nil {
		t.Fatal(err)
	}
}
