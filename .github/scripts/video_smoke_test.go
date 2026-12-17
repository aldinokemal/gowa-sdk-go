package SdkWhatsappWebMultiDevice

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestVideoCallControl(t *testing.T) {
	ctx := context.Background()
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.Header.Get("X-Device-Id") != "desk" || r.URL.RawQuery != "" {
			t.Fatal("expected a device-scoped POST without query parameters")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["video"] != true || body["browser_audio"] != true || body["test_tone"] == true {
			t.Fatal("unexpected video settings")
		}
		if !(r.URL.Path == "/call/start" && body["target"] == "12025550101" ||
			r.URL.Path == "/call/answer" && body["call_id"] == "call-1") {
			t.Fatal("unexpected video request")
		}
		const response = `{"results":{"state":"connecting","video":true,"audio_token":"a","video_token":"v","received_frames":0,"received_video_frames":0,"audio_detected":false}}`
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(response))}, nil
	})}
	calls := NewAPIClient(cfg).CallAPI
	start := NewStartVoiceCallRequest("12025550101")
	start.SetBrowserAudio(true)
	start.SetVideo(true)
	answer := NewAnswerVoiceCallRequest("call-1")
	answer.SetBrowserAudio(true)
	answer.SetVideo(true)
	check := func(response *VoiceCallResponse, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		result := response.Results
		if !result.GetVideo() || result.GetAudioToken() != "a" || result.GetVideoToken() != "v" || !result.HasReceivedVideoFrames() {
			t.Fatal("missing video call response fields")
		}
	}
	outgoing, _, err := calls.StartVoiceCall(ctx).XDeviceId("desk").StartVoiceCallRequest(*start).Execute()
	check(outgoing, err)
	incoming, _, err := calls.AnswerVoiceCall(ctx).XDeviceId("desk").AnswerVoiceCallRequest(*answer).Execute()
	check(incoming, err)
}

func TestVideoStatusCompatibility(t *testing.T) {
	for _, tc := range []struct {
		body  string
		video bool
	}{
		{`{"state":"active","received_frames":5,"audio_detected":true}`, false},
		{`{"state":"ringing","received_frames":0,"audio_detected":false,"video":true}`, true},
		{`{"state":"ended","received_frames":5,"audio_detected":true,"video":true,"received_video_frames":17}`, true},
	} {
		var status VoiceCallResponseResults
		if err := json.Unmarshal([]byte(tc.body), &status); err != nil || status.GetVideo() != tc.video || status.HasVideoToken() {
			t.Fatalf("unexpected call status %s: %v", tc.body, err)
		}
	}
}
