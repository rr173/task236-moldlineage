package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"task236-moldlineage/internal/model"
)

// 路由前缀长度："/api/batches/"=12, "/api/batch/"=11 等统一用前缀匹配。
const prefixBatch = "/api/batches/"

func (s *Server) handleBatchByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, len(prefixBatch))
	if err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalid)
		return
	}
	switch r.Method {
	case http.MethodGet:
		b, err := s.eng.Obs.GetBatch(id)
		if err != nil {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeJSON(w, http.StatusOK, b)
	case http.MethodPost:
		// 子动作：advance / seal
		action := strings.TrimPrefix(r.URL.Path, prefixBatch+strconv.FormatInt(id, 10)+"/")
		switch action {
		case "advance":
			if err := s.eng.Obs.Advance(id); err != nil {
				writeError(w, http.StatusConflict, err)
				return
			}
		case "seal":
			if err := s.eng.Obs.Seal(id); err != nil {
				writeError(w, http.StatusConflict, err)
				return
			}
		default:
			writeError(w, http.StatusNotFound, model.ErrNotFound)
			return
		}
		b, err := s.eng.Obs.GetBatch(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, b)
	default:
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
	}
}
