package SdkWhatsappWebMultiDevice

import (
	"context"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

type releaseTransport func(*http.Request) (*http.Response, error)

func (transport releaseTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestReleaseMultipartSchedule(t *testing.T) {
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: releaseTransport(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost || request.URL.Path != "/send/audio" {
			t.Errorf("unexpected operation %s %s", request.Method, request.URL.Path)
		}
		if got := request.Header.Get("X-Device-Id"); got != "test-device" {
			t.Errorf("X-Device-Id = %q", got)
		}
		if err := request.ParseMultipartForm(1 << 20); err != nil {
			return nil, err
		}
		if got := request.MultipartForm.Value["weekdays"]; !reflect.DeepEqual(got, []string{"1", "3"}) {
			t.Errorf("weekdays = %q, want [1 3]", got)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader("{}")),
		}, nil
	})}
	_, _, err := NewAPIClient(cfg).SendAPI.SendAudio(context.Background()).
		XDeviceId("test-device").Phone("62123").AudioUrl("https://example.com/test.ogg").
		Weekdays([]int32{1, 3}).Execute()
	if err != nil {
		t.Fatal(err)
	}
}
