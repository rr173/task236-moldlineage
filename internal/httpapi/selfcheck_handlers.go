package httpapi

import (
	"net/http"

	"task236-moldlineage/internal/model"
)

func (s *Server) handleSelfCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
		return
	}
	base, err := s.eng.SelfCheck()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"counts": base,
	})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
		return
	}
	batchID := intQuery(r, "batch_id", 0)
	out := map[string]interface{}{}
	if batchID != 0 {
		obsN, err := s.st.Obs.CountByBatch(batchID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		matchN, err := s.st.Match.CountByBatch(batchID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		relC, err := s.st.Relations.CountByStatus(batchID, model.RelationStatusConfirmed)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		candC, err := s.st.Relations.CountByStatus(batchID, model.RelationStatusCandidate)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		snapC, err := s.st.Snapshots.CountByBatch(batchID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		out["batch_id"] = batchID
		out["observations"] = obsN
		out["matches"] = matchN
		out["confirmed_relations"] = relC
		out["candidate_relations"] = candC
		out["snapshots"] = snapC
	} else {
		batches, err := s.st.Batches.Count()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		out["total_batches"] = batches
	}
	writeJSON(w, http.StatusOK, out)
}
