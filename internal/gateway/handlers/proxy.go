package handlers

import (
	"io"
	"net/http"
	"strings"
)

// ProxyHandler handles proxying requests to backend services
type ProxyHandler struct {
	authServiceURL   string
	teamServiceURL   string
	assetServiceURL  string
	workerServiceURL string
	client           *http.Client
}

// NewProxyHandler creates a new proxy handler
func NewProxyHandler(authServiceURL, teamServiceURL, assetServiceURL, workerServiceURL string) *ProxyHandler {
	return &ProxyHandler{
		authServiceURL:   authServiceURL,
		teamServiceURL:   teamServiceURL,
		assetServiceURL:  assetServiceURL,
		workerServiceURL: workerServiceURL,
		client:           &http.Client{},
	}
}

// ProxyRequest proxies a request to the target service
func (h *ProxyHandler) ProxyRequest(w http.ResponseWriter, r *http.Request, targetURL string) {
	// Build target URL
	fullURL := targetURL + r.URL.Path
	if r.URL.RawQuery != "" {
		fullURL += "?" + r.URL.RawQuery
	}

	// Create new request
	proxyReq, err := http.NewRequest(r.Method, fullURL, r.Body)
	if err != nil {
		http.Error(w, "Failed to create proxy request", http.StatusInternalServerError)
		return
	}

	// Copy headers
	for key, values := range r.Header {
		for _, value := range values {
			proxyReq.Header.Add(key, value)
		}
	}

	// Send request
	resp, err := h.client.Do(proxyReq)
	if err != nil {
		http.Error(w, "Failed to proxy request", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// Copy status code
	w.WriteHeader(resp.StatusCode)

	// Copy body
	io.Copy(w, resp.Body)
}

// ProxyAuth proxies to auth service
func (h *ProxyHandler) ProxyAuth(w http.ResponseWriter, r *http.Request) {
	// Remove /api/v1/auth prefix
	r.URL.Path = strings.TrimPrefix(r.URL.Path, "/api/v1")
	h.ProxyRequest(w, r, h.authServiceURL)
}

// ProxyTeam proxies to team service
func (h *ProxyHandler) ProxyTeam(w http.ResponseWriter, r *http.Request) {
	// Remove /api/v1 prefix
	r.URL.Path = strings.TrimPrefix(r.URL.Path, "/api/v1")
	h.ProxyRequest(w, r, h.teamServiceURL)
}

// ProxyAsset proxies to asset service
func (h *ProxyHandler) ProxyAsset(w http.ResponseWriter, r *http.Request) {
	// Remove /api/v1 prefix
	r.URL.Path = strings.TrimPrefix(r.URL.Path, "/api/v1")
	h.ProxyRequest(w, r, h.assetServiceURL)
}

// ProxyWorker proxies to worker service
func (h *ProxyHandler) ProxyWorker(w http.ResponseWriter, r *http.Request) {
	// Remove /api/v1 prefix
	r.URL.Path = strings.TrimPrefix(r.URL.Path, "/api/v1")
	h.ProxyRequest(w, r, h.workerServiceURL)
}
