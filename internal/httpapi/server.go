// Package httpapi 提供 HTTP JSON API 层，路由统一以 /api 为前缀。
package httpapi

import (
	"log"
	"net/http"
	"time"

	"task176-citeprop/internal/service"
)

// Server 是 HTTP 服务：持有业务门面并注册全部路由。
type Server struct {
	svc *service.Service
}

// NewServer 创建 HTTP 服务。
func NewServer(svc *service.Service) *Server { return &Server{svc: svc} }

// Handler 返回完整的路由处理器。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// 文献版本
	mux.HandleFunc("POST /api/versions", s.handleCreateVersion)
	mux.HandleFunc("GET /api/versions", s.handleListVersions)
	mux.HandleFunc("GET /api/versions/{id}", s.handleGetVersion)
	mux.HandleFunc("POST /api/versions/{id}/register", s.handleRegisterVersion)
	mux.HandleFunc("POST /api/versions/{id}/correct", s.handleCorrectVersion)
	mux.HandleFunc("POST /api/versions/{id}/withdraw", s.handleWithdrawVersion)

	// 断言
	mux.HandleFunc("POST /api/assertions", s.handleCreateAssertion)
	mux.HandleFunc("GET /api/assertions", s.handleListAssertions)
	mux.HandleFunc("GET /api/assertions/{id}", s.handleGetAssertion)
	mux.HandleFunc("POST /api/assertions/{id}/challenge", s.handleChallengeAssertion)
	mux.HandleFunc("POST /api/assertions/{id}/confirm", s.handleConfirmAssertion)
	mux.HandleFunc("POST /api/assertions/{id}/revoke", s.handleRevokeAssertion)

	// 引用边
	mux.HandleFunc("POST /api/citations", s.handleCreateCitation)
	mux.HandleFunc("GET /api/citations", s.handleListCitations)
	mux.HandleFunc("GET /api/citations/{id}", s.handleGetCitation)
	mux.HandleFunc("PUT /api/citations/{id}", s.handleReclassifyCitation)
	mux.HandleFunc("POST /api/citations/{id}/miscite", s.handleMarkMiscited)

	// 传播与影响
	mux.HandleFunc("POST /api/corrections", s.handlePublishCorrection)
	mux.HandleFunc("GET /api/corrections", s.handleListCorrections)
	mux.HandleFunc("GET /api/corrections/{id}", s.handleGetCorrection)
	mux.HandleFunc("GET /api/runs/{id}", s.handleGetRun)
	mux.HandleFunc("GET /api/runs/{id}/impacts", s.handleRunImpacts)
	mux.HandleFunc("GET /api/impacts/{id}/path", s.handleImpactPath)
	mux.HandleFunc("POST /api/impacts/{id}/verdict", s.handleSubmitVerdict)
	mux.HandleFunc("GET /api/disputes", s.handleListDisputes)

	// 通告与摘要
	mux.HandleFunc("POST /api/notices/{id}/publish", s.handlePublishNotice)
	mux.HandleFunc("GET /api/notices", s.handleListNotices)
	mux.HandleFunc("GET /api/notices/{id}", s.handleGetNotice)
	mux.HandleFunc("POST /api/subscriptions", s.handleCreateSubscription)
	mux.HandleFunc("POST /api/digests", s.handleBuildDigest)
	mux.HandleFunc("GET /api/digests", s.handleListDigests)

	// 系统
	mux.HandleFunc("GET /api/stats", s.handleStats)
	mux.HandleFunc("GET /api/health", s.handleHealth)

	return withLogging(mux)
}

// withLogging 记录请求方法、路径与耗时。
func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start).Round(time.Microsecond))
	})
}
