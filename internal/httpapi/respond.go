// Package httpapi 暴露古钱币铸造模具谱系推断服务的 HTTP API（前缀 /api）。
package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"task236-moldlineage/internal/model"
)

// writeJSON 写 JSON 响应。
func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError 写标准错误响应。
func writeError(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]interface{}{
		"error": err.Error(),
	})
}

func writeDomainError(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	switch {
	case errors.Is(err, model.ErrNotFound):
		code = http.StatusNotFound
	case errors.Is(err, model.ErrInvalid):
		code = http.StatusBadRequest
	case errors.Is(err, model.ErrConflict), errors.Is(err, model.ErrLocked), errors.Is(err, model.ErrDuplicate):
		code = http.StatusConflict
	}
	writeError(w, code, err)
}

// decodeJSON 解码请求体为 v。
func decodeJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	return dec.Decode(v)
}
