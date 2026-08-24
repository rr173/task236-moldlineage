package httpapi

import (
	"net/http"
	"strconv"

	"task236-moldlineage/internal/model"
)

const prefixObs = "/api/observations"
const prefixObsID = "/api/observations/"

func (s *Server) handleObservations(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var body struct {
			BatchID      int64   `json:"batch_id"`
			Denomination string  `json:"denomination"`
			Weight       float64 `json:"weight"`
			WeightErr    float64 `json:"weight_err"`
			Diameter     float64 `json:"diameter"`
			DiameterErr  float64 `json:"diameter_err"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		o, err := s.eng.Obs.ImportObservation(body.BatchID, body.Denomination, body.Weight, body.WeightErr, body.Diameter, body.DiameterErr)
		if err != nil {
			if err == model.ErrDuplicate {
				writeError(w, http.StatusConflict, err)
				return
			}
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusCreated, o)
	default:
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
	}
}

func (s *Server) handleObservationByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, len(prefixObsID))
	if err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalid)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
		return
	}
	o, err := s.st.Obs.Get(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func intQuery(r *http.Request, key string, def int64) int64 {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return def
	}
	return n
}
