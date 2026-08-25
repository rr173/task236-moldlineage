package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"task236-moldlineage/internal/model"
)

const prefixFeat = "/api/features"
const prefixFeatID = "/api/features/"

func (s *Server) handleFeatures(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var body struct {
			ObservationID int64   `json:"observation_id"`
			Kind          string  `json:"kind"`
			X             float64 `json:"x"`
			Y             float64 `json:"y"`
			Angle         float64 `json:"angle"`
			Scale         float64 `json:"scale"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		f, err := s.eng.Feature.Add(body.ObservationID, body.Kind, body.X, body.Y, body.Angle, body.Scale)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusCreated, f)
	default:
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
	}
}

func (s *Server) handleFeatureByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, len(prefixFeatID))
	if err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalid)
		return
	}
	if r.Method == http.MethodGet {
		f, err := s.eng.Feature.Get(id)
		if err != nil {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeJSON(w, http.StatusOK, f)
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
		return
	}
	action := strings.TrimPrefix(r.URL.Path, prefixFeatID+strconv.FormatInt(id, 10)+"/")
	var body struct {
		Reason string `json:"reason"`
	}
	_ = decodeJSON(r, &body)
	var ferr error
	switch action {
	case "validate":
		ferr = s.eng.Feature.Validate(id)
	case "worn":
		ferr = s.eng.Feature.MarkWorn(id)
	case "exclude":
		ferr = s.eng.Feature.Exclude(id, body.Reason)
	default:
		writeError(w, http.StatusNotFound, model.ErrNotFound)
		return
	}
	if ferr != nil {
		writeError(w, http.StatusBadRequest, ferr)
		return
	}
	f, err := s.eng.Feature.Get(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}
