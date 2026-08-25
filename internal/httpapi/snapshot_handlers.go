package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"task236-moldlineage/internal/model"
)

const prefixSnap = "/api/snapshots"
const prefixSnapID = "/api/snapshots/"

func (s *Server) handleSnapshots(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		batchID := intQuery(r, "batch_id", 0)
		if batchID == 0 {
			writeError(w, http.StatusBadRequest, model.ErrInvalid)
			return
		}
		list, err := s.eng.Lineage.ListSnapshots(batchID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	case http.MethodPost:
		var body struct {
			BatchID       int64  `json:"batch_id"`
			Name          string `json:"name"`
			ParentID      *int64 `json:"parent_id"`
			RelationCount int    `json:"relation_count"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		snap, err := s.eng.Lineage.CreateSnapshot(body.BatchID, body.Name, body.ParentID, body.RelationCount)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusCreated, snap)
	default:
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
	}
}

func (s *Server) handleSnapshotByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, len(prefixSnapID))
	if err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalid)
		return
	}
	if r.Method == http.MethodGet {
		snap, err := s.st.Snapshots.Get(id)
		if err != nil {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeJSON(w, http.StatusOK, snap)
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
		return
	}
	action := strings.TrimPrefix(r.URL.Path, prefixSnapID+strconv.FormatInt(id, 10)+"/")
	var serr error
	switch action {
	case "publish":
		serr = s.eng.Lineage.PublishSnapshot(id)
	case "supersede":
		serr = s.eng.Lineage.SupersedeSnapshot(id)
	default:
		writeError(w, http.StatusNotFound, model.ErrNotFound)
		return
	}
	if serr != nil {
		writeError(w, http.StatusConflict, serr)
		return
	}
	snap, err := s.st.Snapshots.Get(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, snap)
}
