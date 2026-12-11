package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/guowanghushifu/mkv-maker/internal/media/bdinfo"
	"github.com/guowanghushifu/mkv-maker/internal/remux"
)

type DraftsHandler struct{}

type previewFilenameResponse struct {
	Filename string `json:"filename"`
}

const draftPreviewBodyLimit = 64 << 10

func NewDraftsHandler() *DraftsHandler {
	return &DraftsHandler{}
}

func (h *DraftsHandler) PreviewFilename(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		remux.Draft
		BDInfoText string `json:"bdinfoText"`
	}
	if !decodeJSONBodyLimited(w, r, bdinfoBodyLimit+draftPreviewBodyLimit, &req) {
		return
	}
	if req.BDInfoText != "" {
		if parsed, err := bdinfo.Parse(req.BDInfoText); err == nil {
			req.Video.HDRType = parsed.Video.HDRType
			req.EnableDV = req.EnableDV && parsed.DVMergeEnabled
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(previewFilenameResponse{
		Filename: remux.BuildFilename(req.Draft),
	}); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}
