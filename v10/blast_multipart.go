package SdkWhatsappWebMultiDevice

import (
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path/filepath"
	"strings"
)

// OpenAPI Generator ignores the per-part encodings on Blast uploads.
// Keep the generated client's existing behavior for all other requests.
func createUploadPart(w *multipart.Writer, path string, file formFile) (io.Writer, error) {
	name, filename := file.formFileName, filepath.Base(file.fileName)
	if !strings.HasSuffix(path, "/send/blasts") && !strings.HasSuffix(path, "/send/blasts/preview") {
		return w.CreateFormFile(name, filename)
	}

	var contentType string
	switch name {
	case "recipients_csv":
		contentType = "text/csv"
	case "image", "video":
		contentType = http.DetectContentType(file.fileBytes)
		// The detector reports Matroska's shared EBML signature as WebM.
		// Some MP4 brands also lack the signature needed for sniffing.
		if name == "video" {
			switch strings.ToLower(filepath.Ext(filename)) {
			case ".mkv":
				contentType = "video/x-matroska"
			case ".mp4":
				contentType = "video/mp4"
			}
		}
	default:
		return w.CreateFormFile(name, filename)
	}
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{"name": name, "filename": filename}))
	h.Set("Content-Type", contentType)
	return w.CreatePart(h)
}
