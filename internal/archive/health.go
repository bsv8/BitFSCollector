package archive

import (
	"encoding/json"
	"net/http"
	"time"

	collector "github.com/bsv8/BitFSCollectorProtocol/collector"
)

// HandleHealth 实现 GET /v1/health（collector.HealthPath）：无需签名、不读写归档，
// 只证明服务进程存活并返回协议版本与服务端时间。
// 响应字段：Version 协议版本（当前唯一合法值 1）；Status 服务状态（健康时为 "ok"）；
// Time 服务端时间（UTC，RFC3339）。
// 路径与响应类型直接引用协议 SDK（collector.HealthPath／collector.HealthResponse），
// 不在服务器中复制定义；开发期 go.mod 以本地 replace 指向协议仓，
// 协议发版后去掉 replace 并锁定已发布版本。
func HandleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, collector.CodeMalformedRequest, "method not allowed")
		return
	}
	body, err := json.Marshal(collector.HealthResponse{
		Version: collector.SubmissionVersion,
		Status:  "ok",
		Time:    time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, collector.CodeStorageFailed, "encode failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
