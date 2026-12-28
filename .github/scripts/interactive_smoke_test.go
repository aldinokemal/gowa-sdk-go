package SdkWhatsappWebMultiDevice

import (
	"encoding/json"
	"math"
	"testing"
)

func TestReleaseTemplateReplyIndex(t *testing.T) {
	reply := NewSendInteractiveReplyRequest("12025550101", "menu", "template", "Sales")
	reply.SetSelectedId("sales")
	// The server accepts uint32. An unformatted OpenAPI integer generates int32.
	reply.SetIndex(math.MaxUint32)
	body, err := json.Marshal(reply)
	if err != nil {
		t.Fatal(err)
	}
	var sent struct {
		Index uint32 `json:"index"`
	}
	if err := json.Unmarshal(body, &sent); err != nil {
		t.Fatal(err)
	}
	if sent.Index != math.MaxUint32 {
		t.Fatalf("template index = %d, want %d", sent.Index, uint32(math.MaxUint32))
	}
}
