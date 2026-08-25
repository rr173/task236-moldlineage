package httpapi

import (
	"net/http"
	"strconv"

	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/service"
	"task236-moldlineage/internal/store"
)

// Server 持有各 store 与编排引擎，提供 HTTP 路由。
type Server struct {
	eng *service.Engine
	st  *store.Stores
}

// NewServer 构造 HTTP 服务。
func NewServer(eng *service.Engine, st *store.Stores) *Server {
	return &Server{eng: eng, st: st}
}

// Register 注册全部 /api 路由。
func (s *Server) Register(mux *http.ServeMux) {
	// 将每个用户入口显式注册为方法+路径模式，便于审计路由覆盖和入口职责。
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/batches", s.handleBatches)
	mux.HandleFunc("POST /api/batches", s.handleBatches)
	mux.HandleFunc("GET /api/batches/{id}", s.handleBatchByID)
	mux.HandleFunc("POST /api/batches/{id}/advance", s.handleBatchByID)
	mux.HandleFunc("POST /api/batches/{id}/seal", s.handleBatchByID)
	mux.HandleFunc("POST /api/observations", s.handleObservations)
	mux.HandleFunc("GET /api/observations/{id}", s.handleObservationByID)
	mux.HandleFunc("POST /api/features", s.handleFeatures)
	mux.HandleFunc("GET /api/features/{id}", s.handleFeatureByID)
	mux.HandleFunc("POST /api/features/{id}/validate", s.handleFeatureByID)
	mux.HandleFunc("POST /api/features/{id}/worn", s.handleFeatureByID)
	mux.HandleFunc("POST /api/features/{id}/exclude", s.handleFeatureByID)
	mux.HandleFunc("POST /api/infer", s.handleInfer)
	mux.HandleFunc("GET /api/matches", s.handleMatches)
	mux.HandleFunc("GET /api/relations", s.handleRelations)
	mux.HandleFunc("GET /api/relations/{batch}/{a}/{b}", s.handleRelationByID)
	mux.HandleFunc("POST /api/relations/{batch}/{a}/{b}/confirm", s.handleRelationByID)
	mux.HandleFunc("POST /api/relations/{batch}/{a}/{b}/reject", s.handleRelationByID)
	mux.HandleFunc("POST /api/relations/{batch}/{a}/{b}/mutual", s.handleRelationByID)
	mux.HandleFunc("GET /api/snapshots", s.handleSnapshots)
	mux.HandleFunc("POST /api/snapshots", s.handleSnapshots)
	mux.HandleFunc("GET /api/snapshots/{id}", s.handleSnapshotByID)
	mux.HandleFunc("POST /api/snapshots/{id}/publish", s.handleSnapshotByID)
	mux.HandleFunc("POST /api/snapshots/{id}/supersede", s.handleSnapshotByID)
	mux.HandleFunc("GET /api/selfcheck", s.handleSelfCheck)
	mux.HandleFunc("GET /api/stats", s.handleStats)
}

func parseID(path string, prefixLen int) (int64, error) {
	s := path[prefixLen:]
	// 去除可能的子路径（如 /api/batches/3/advance）。
	for i, c := range s {
		if c < '0' || c > '9' {
			s = s[:i]
			break
		}
	}
	return strconv.ParseInt(s, 10, 64)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "moldlineage"})
}

func (s *Server) handleBatches(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := s.eng.Obs.ListBatches()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	case http.MethodPost:
		var body struct {
			Name   string `json:"name"`
			Source string `json:"source"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		b, err := s.eng.Obs.CreateBatch(body.Name, body.Source)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusCreated, b)
	default:
		writeError(w, http.StatusMethodNotAllowed, model.ErrInvalid)
	}
}
