package SdkWhatsappWebMultiDevice

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReleaseBlastMultipart(t *testing.T) {
	const csv = "phone,name\n12025550100,Ada\n"
	path := filepath.Join(t.TempDir(), "recipients.csv")
	if err := os.WriteFile(path, []byte(csv), 0600); err != nil {
		t.Fatal(err)
	}
	// The generated client consumes and closes each upload.
	upload := func() *os.File {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}

	wantPath, wantKey := "/send/blasts/preview", ""
	wantFields := map[string][]string{}
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Path != wantPath ||
			r.Header.Get("X-Device-Id") != "desk" || r.Header.Get("Idempotency-Key") != wantKey {
			t.Fatalf("expected a device-scoped POST to %s with Idempotency-Key %q", wantPath, wantKey)
		}
		f, header, err := r.FormFile("recipients_csv")
		if err != nil {
			return nil, err
		}
		defer f.Close()
		body, err := io.ReadAll(f)
		if err != nil || string(body) != csv || header.Filename != "recipients.csv" || len(r.MultipartForm.File["recipients_csv"]) != 1 {
			t.Fatal("incorrect recipients_csv upload")
		}
		if !reflect.DeepEqual(r.MultipartForm.Value, wantFields) {
			t.Fatalf("%s fields = %v, want %v", wantPath, r.MultipartForm.Value, wantFields)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})}
	send := NewAPIClient(cfg).SendAPI
	ctx := context.Background()
	preview := send.PreviewBlast(ctx).XDeviceId("desk")
	_, _, err := preview.RecipientsCsv(upload()).Execute()
	if err != nil {
		t.Fatal(err)
	}
	wantFields = map[string][]string{
		"name": {"Reminders"}, "message_type": {"text"}, "template": {"Hi {{name}}"},
	}
	_, _, err = preview.RecipientsCsv(upload()).Name("Reminders").MessageType("text").Template("Hi {{name}}").Execute()
	if err != nil {
		t.Fatal(err)
	}
	wantPath, wantKey = "/send/blasts", "blast-1"
	wantFields["sender_ref"] = []string{"sender-1"}
	_, _, err = send.CreateBlast(ctx).XDeviceId("desk").RecipientsCsv(upload()).
		Name("Reminders").MessageType("text").Template("Hi {{name}}").SenderRef("sender-1").IdempotencyKey("blast-1").Execute()
	if err != nil {
		t.Fatal(err)
	}
}

func TestReleaseBlastQueriesAndActions(t *testing.T) {
	var got []string
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("X-Device-Id") != "desk" || r.Header.Get("Idempotency-Key") != "" {
			t.Fatalf("unexpected device or retry header on %s", r.URL.Path)
		}
		got = append(got, r.Method+" "+r.URL.RequestURI())
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})}
	send := NewAPIClient(cfg).SendAPI
	ctx := context.Background()
	check := func(_ any, _ *http.Response, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(send.ListBlasts(ctx).XDeviceId("desk").Status(BLAST_QUEUED).Limit(5).Offset(10).Execute())
	check(send.GetBlast(ctx, "job-1").XDeviceId("desk").Execute())
	check(send.ListBlastRecipients(ctx, "job-1").XDeviceId("desk").Status(RECIPIENT_SENT).Limit(5).Offset(10).Execute())
	check(send.PauseBlast(ctx, "job-1").XDeviceId("desk").Execute())
	check(send.ResumeBlast(ctx, "job-1").XDeviceId("desk").Execute())
	check(send.CancelBlast(ctx, "job-1").XDeviceId("desk").Execute())
	want := []string{
		"GET /send/blasts?limit=5&offset=10&status=queued",
		"GET /send/blasts/job-1",
		"GET /send/blasts/job-1/recipients?limit=5&offset=10&status=sent",
		"POST /send/blasts/job-1/pause",
		"POST /send/blasts/job-1/resume",
		"POST /send/blasts/job-1/cancel",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Blast requests = %q, want %q", got, want)
	}
}

func TestReleaseBlastMediaParts(t *testing.T) {
	open := func(name, contents string) *os.File {
		t.Helper()
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	// Sniff an extensionless PNG and recognize an MKV despite the WebM signature.
	cfg := NewConfiguration()
	cfg.Servers[0].URL = "https://example.invalid/gowa"
	want := map[string]string{
		"recipients_csv": "text/csv", "image": "image/png",
		"video": "video/x-matroska", "file": "application/octet-stream",
	}
	cfg.HTTPClient = &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
		if err := r.ParseMultipartForm(1024); err != nil {
			t.Fatal(err)
		}
		kind := r.FormValue("message_type")
		for _, field := range []string{"recipients_csv", kind} {
			files := r.MultipartForm.File[field]
			if len(files) != 1 || files[0].Header.Get("Content-Type") != want[field] {
				t.Errorf("%s expected one %s part of type %s", r.URL.Path, field, want[field])
			}
		}
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})}
	send := NewAPIClient(cfg).SendAPI
	ctx := context.Background()
	for _, kind := range []string{"image", "video", "file"} {
		const csv = "phone\n12025550100\n"
		preview := send.PreviewBlast(ctx).Name("Media").MessageType(kind).RecipientsCsv(open("list.csv", csv))
		create := send.CreateBlast(ctx).Name("Media").MessageType(kind).RecipientsCsv(open("list.csv", csv))
		switch kind {
		case "image":
			const png = "\x89PNG\r\n\x1a\n"
			preview, create = preview.Image(open("photo", png)), create.Image(open("photo", png))
		case "video":
			const mkv = "\x1a\x45\xdf\xa3"
			preview, create = preview.Video(open("clip.MKV", mkv)), create.Video(open("clip.MKV", mkv))
		case "file":
			preview, create = preview.File(open("doc.txt", "fixture")), create.File(open("doc.txt", "fixture"))
		}
		if _, _, err := preview.Execute(); err != nil {
			t.Fatal(err)
		}
		if _, _, err := create.Execute(); err != nil {
			t.Fatal(err)
		}
	}
}
