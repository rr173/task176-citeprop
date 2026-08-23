package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"task176-citeprop/internal/model"
)

// ok 写成功 JSON 响应。
func ok(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("写入响应失败: %v", err)
	}
}

// fail 将领域错误映射为 HTTP 错误响应。
func fail(w http.ResponseWriter, err error) {
	de := model.AsDomain(err)
	payload := map[string]any{
		"error":   de.Message,
		"kind":    de.Kind,
		"success": false,
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(de.HTTPStatus())
	_ = json.NewEncoder(w).Encode(payload)
}

// decodeJSON 解析请求体并做基本错误包装。
func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// queryInt 读取查询参数中的整数，缺省返回 def。
func queryInt(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

// queryString 读取查询参数，缺省返回 def。
func queryString(r *http.Request, key, def string) string {
	if v := r.URL.Query().Get(key); v != "" {
		return v
	}
	return def
}
