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
	p := "/api"
	mux.HandleFunc(p+"/health", s.handleHealth)

	// 批次
	mux.HandleFunc(p+"/batches", s.handleBatches)            // GET 列表 / POST 创建
	mux.HandleFunc(p+"/batches/", s.handleBatchByID)        // GET/POST advance/POST seal

	// 观察
	mux.HandleFunc(p+"/observations", s.handleObservations)  // POST 导入
	mux.HandleFunc(p+"/observations/", s.handleObservationByID)

	// 特征
	mux.HandleFunc(p+"/features", s.handleFeatures)          // POST 添加
	mux.HandleFunc(p+"/features/", s.handleFeatureByID)      // POST validate/worn/exclude

	// 匹配与推断
	mux.HandleFunc(p+"/infer", s.handleInfer)                // POST 推断一对
	mux.HandleFunc(p+"/matches", s.handleMatches)            // GET 列出稳定匹配

	// 关系
	mux.HandleFunc(p+"/relations", s.handleRelations)        // GET 列关系
	mux.HandleFunc(p+"/relations/", s.handleRelationByID)     // POST confirm/reject/mutual

	// 谱系快照
	mux.HandleFunc(p+"/snapshots", s.handleSnapshots)        // GET 列表 / POST 创建
	mux.HandleFunc(p+"/snapshots/", s.handleSnapshotByID)   // POST publish/supersede

	// 自检
	mux.HandleFunc(p+"/selfcheck", s.handleSelfCheck)        // GET 自检
	mux.HandleFunc(p+"/stats", s.handleStats)               // GET 统计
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
