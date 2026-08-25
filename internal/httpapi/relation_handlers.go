package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"task236-moldlineage/internal/model"
)

const prefixRel = "/api/relations"
const prefixRelID = "/api/relations/"

func (s *Server) handleRelations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
		return
	}
	batchID := intQuery(r, "batch_id", 0)
	if batchID == 0 {
		writeError(w, http.StatusBadRequest, model.ErrInvalid)
		return
	}
	list, err := s.eng.Lineage.ListRelations(batchID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleRelationByID(w http.ResponseWriter, r *http.Request) {
	// 路径形如 /api/relations/{batchID}/{obsA}/{obsB}/{action}
	rest := strings.TrimPrefix(r.URL.Path, prefixRel+"/")
	parts := strings.Split(rest, "/")
	if r.Method == http.MethodGet && len(parts) == 3 {
		batchID, e1 := strconv.ParseInt(parts[0], 10, 64)
		obsA, e2 := strconv.ParseInt(parts[1], 10, 64)
		obsB, e3 := strconv.ParseInt(parts[2], 10, 64)
		if e1 != nil || e2 != nil || e3 != nil {
			writeError(w, http.StatusBadRequest, model.ErrInvalid)
			return
		}
		rel, err := s.eng.Lineage.GetRelation(batchID, obsA, obsB)
		if err != nil {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeJSON(w, http.StatusOK, rel)
		return
	}
	if len(parts) != 4 {
		writeError(w, http.StatusBadRequest, model.ErrInvalid)
		return
	}
	batchID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalid)
		return
	}
	obsA, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalid)
		return
	}
	obsB, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalid)
		return
	}
	action := parts[3]
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
		return
	}
	var rerr error
	switch action {
	case "confirm":
		rerr = s.eng.Lineage.Confirm(batchID, obsA, obsB)
	case "reject":
		rerr = s.eng.Lineage.Reject(batchID, obsA, obsB)
	case "mutual":
		rerr = s.eng.Lineage.MarkMutual(batchID, obsA, obsB)
	default:
		writeError(w, http.StatusNotFound, model.ErrNotFound)
		return
	}
	if rerr != nil {
		writeError(w, http.StatusConflict, rerr)
		return
	}
	rel, err := s.eng.Lineage.GetRelation(batchID, obsA, obsB)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, rel)
}
