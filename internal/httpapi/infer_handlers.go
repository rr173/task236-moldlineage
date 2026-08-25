package httpapi

import (
	"net/http"

	"task236-moldlineage/internal/model"
)

const prefixInfer = "/api/infer"

func (s *Server) handleInfer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
		return
	}
	var body struct {
		BatchID int64 `json:"batch_id"`
		ObsA    int64 `json:"obs_a"`
		ObsB    int64 `json:"obs_b"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	rel, err := s.eng.Matching.InferPair(body.BatchID, body.ObsA, body.ObsB)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, rel)
}

func (s *Server) handleMatches(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
		return
	}
	obsA := intQuery(r, "obs_a", 0)
	obsB := intQuery(r, "obs_b", 0)
	if obsA == 0 || obsB == 0 {
		writeError(w, http.StatusBadRequest, model.ErrInvalid)
		return
	}
	ms, err := s.st.Match.ListStableByPair(obsA, obsB)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, ms)
}
