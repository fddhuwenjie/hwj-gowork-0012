package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"blindreview/internal/domain"
	"blindreview/internal/service"
)

// Router 创建 HTTP 路由
func NewRouter(svc *service.Service) *http.ServeMux {
	mux := http.NewServeMux()
	h := &Handler{svc: svc}
	mux.HandleFunc("/api/v1/samples", h.handleSamples)
	mux.HandleFunc("/api/v1/sessions", h.handleSessions)
	mux.HandleFunc("/api/v1/sessions/", h.handleSessionSubroutes)
	return mux
}

// Handler 持有服务实例
type Handler struct {
	svc *service.Service
}

// 统一 JSON 响应
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// handleSamples 处理 /api/v1/samples 的 POST (登记样品)
func (h *Handler) handleSamples(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		ID          string `json:"id"`
		RealCode    string `json:"real_code"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	sample, err := h.svc.RegisterSample(req.ID, req.RealCode, req.Name, req.Description)
	if err != nil {
		if err == domain.ErrAlreadyExists {
			writeError(w, http.StatusConflict, err.Error())
		} else {
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusCreated, sample)
}

// handleSessions 处理 /api/v1/sessions 的 POST (创建场次)
func (h *Handler) handleSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	session, err := h.svc.CreateSession(req.ID)
	if err != nil {
		if err == domain.ErrAlreadyExists {
			writeError(w, http.StatusConflict, err.Error())
		} else {
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusCreated, session)
}

// handleSessionSubroutes 处理 /api/v1/sessions/{id}/... 的所有子路径
func (h *Handler) handleSessionSubroutes(w http.ResponseWriter, r *http.Request) {
	// 路径格式: /api/v1/sessions/{sessionID}/{action}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/sessions/"), "/")
	if len(parts) < 2 {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	sessionID := parts[0]
	action := parts[1]

	switch action {
	case "blinds":
		if r.Method == http.MethodPost {
			h.handleGenerateBlinds(w, r, sessionID)
		} else {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	case "samples":
		if r.Method == http.MethodGet {
			h.handleGetSessionSamples(w, r, sessionID)
		} else {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	case "scores":
		if r.Method == http.MethodPost {
			h.handleSubmitScore(w, r, sessionID)
		} else {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	case "end":
		if r.Method == http.MethodPost {
			h.handleEndSession(w, r, sessionID)
		} else {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	case "results":
		if r.Method == http.MethodGet {
			h.handleGetResults(w, r, sessionID)
		} else {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	default:
		writeError(w, http.StatusNotFound, "not found")
	}
}

// handleGenerateBlinds POST /api/v1/sessions/{id}/blinds
func (h *Handler) handleGenerateBlinds(w http.ResponseWriter, r *http.Request, sessionID string) {
	assignments, err := h.svc.GenerateBlindCodes(sessionID)
	if err != nil {
		status := http.StatusInternalServerError
		switch err {
		case domain.ErrSessionEnded:
			status = http.StatusConflict
		case domain.ErrNotFound:
			status = http.StatusNotFound
		default:
			status = http.StatusBadRequest
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"assignments": assignments})
}

// handleGetSessionSamples GET /api/v1/sessions/{id}/samples
func (h *Handler) handleGetSessionSamples(w http.ResponseWriter, r *http.Request, sessionID string) {
	results, err := h.svc.GetSessionSamples(sessionID)
	if err != nil {
		if err == domain.ErrNotFound {
			writeError(w, http.StatusNotFound, err.Error())
		} else {
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"samples": results})
}

// handleSubmitScore POST /api/v1/sessions/{id}/scores
func (h *Handler) handleSubmitScore(w http.ResponseWriter, r *http.Request, sessionID string) {
	var req struct {
		BlindCode string  `json:"blind_code"`
		JudgeID   string  `json:"judge_id"`
		Score     float64 `json:"score"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	err := h.svc.SubmitScore(sessionID, req.BlindCode, req.JudgeID, req.Score)
	if err != nil {
		status := http.StatusInternalServerError
		switch err {
		case domain.ErrSessionEnded:
			status = http.StatusConflict
		case domain.ErrNotFound, domain.ErrBlindCodeNotAssigned:
			status = http.StatusNotFound
		case domain.ErrDuplicateScore:
			status = http.StatusConflict
		case domain.ErrInvalidScore:
			status = http.StatusBadRequest
		default:
			status = http.StatusBadRequest
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

// handleEndSession POST /api/v1/sessions/{id}/end
func (h *Handler) handleEndSession(w http.ResponseWriter, r *http.Request, sessionID string) {
	err := h.svc.EndSession(sessionID)
	if err != nil {
		status := http.StatusInternalServerError
		switch err {
		case domain.ErrSessionEnded:
			status = http.StatusConflict
		case domain.ErrNotFound:
			status = http.StatusNotFound
		default:
			status = http.StatusBadRequest
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ended"})
}

// handleGetResults GET /api/v1/sessions/{id}/results
func (h *Handler) handleGetResults(w http.ResponseWriter, r *http.Request, sessionID string) {
	results, err := h.svc.GetSessionResults(sessionID)
	if err != nil {
		status := http.StatusInternalServerError
		switch err {
		case domain.ErrSessionNotEnded:
			status = http.StatusConflict
		case domain.ErrNotFound:
			status = http.StatusNotFound
		default:
			status = http.StatusBadRequest
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"results": results})
}
