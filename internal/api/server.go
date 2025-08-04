package api

import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"
    
    "github.com/gorilla/mux"
    "github.com/rs/cors"
    "github.com/sirupsen/logrus"
    "github.com/yourorg/infradoc/internal/database"
    "github.com/yourorg/infradoc/internal/cache"
)

type Server struct {
    db    *database.Database
    cache *cache.RedisCache
    port  int
}

func NewServer(db *database.Database, cache *cache.RedisCache, port int) *Server {
    return &Server{
        db:    db,
        cache: cache,
        port:  port,
    }
}

func (s *Server) Start() error {
    router := mux.NewRouter()
    
    // Health check
    router.HandleFunc("/health", s.healthHandler).Methods("GET")
    
    // API routes
    router.HandleFunc("/api/scans", s.getScansHandler).Methods("GET")
    router.HandleFunc("/api/scans/{id}", s.getScanHandler).Methods("GET")
    router.HandleFunc("/api/scan", s.createScanHandler).Methods("POST")
    router.HandleFunc("/api/statistics", s.getStatsHandler).Methods("GET")
    router.HandleFunc("/api/scans/{id}/graph", s.getGraphHandler).Methods("GET")
    router.HandleFunc("/api/resources/search", s.searchResourcesHandler).Methods("GET")
    
    // Setup CORS
    c := cors.New(cors.Options{
        AllowedOrigins: []string{"*"},
        AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowedHeaders: []string{"*"},
    })
    
    handler := c.Handler(router)
    
    addr := fmt.Sprintf(":%d", s.port)
    logrus.Infof("API server listening on %s", addr)
    
    return http.ListenAndServe(addr, handler)
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "status": "healthy",
        "time":   time.Now().Format(time.RFC3339),
    })
}

func (s *Server) getScansHandler(w http.ResponseWriter, r *http.Request) {
    scans, err := s.db.GetRecentScans(10)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(scans)
}

func (s *Server) getScanHandler(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    scanID := vars["id"]
    
    scan, err := s.db.GetScan(scanID)
    if err != nil {
        http.Error(w, "Scan not found", http.StatusNotFound)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(scan)
}

func (s *Server) createScanHandler(w http.ResponseWriter, r *http.Request) {
    var req map[string]string
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    response := map[string]string{
        "scan_id": "test-scan-" + time.Now().Format("20060102150405"),
        "status":  "started",
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (s *Server) getStatsHandler(w http.ResponseWriter, r *http.Request) {
    stats, err := s.db.GetStatistics()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(stats)
}

func (s *Server) getGraphHandler(w http.ResponseWriter, r *http.Request) {
    graph := map[string]interface{}{
        "nodes": []map[string]interface{}{
            {"id": "vpc", "label": "VPC", "type": "resource", "group": "aws"},
            {"id": "subnet1", "label": "Subnet 1", "type": "resource", "group": "aws"},
            {"id": "subnet2", "label": "Subnet 2", "type": "resource", "group": "aws"},
            {"id": "instance1", "label": "Web Server", "type": "resource", "group": "aws"},
        },
        "edges": []map[string]interface{}{
            {"id": "e1", "source": "subnet1", "target": "vpc", "label": "belongs_to"},
            {"id": "e2", "source": "subnet2", "target": "vpc", "label": "belongs_to"},
            {"id": "e3", "source": "instance1", "target": "subnet1", "label": "deployed_in"},
        },
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(graph)
}

func (s *Server) searchResourcesHandler(w http.ResponseWriter, r *http.Request) {
    query := r.URL.Query().Get("q")
    resourceType := r.URL.Query().Get("type")
    provider := r.URL.Query().Get("provider")
    
    resources, err := s.db.SearchResources(query, resourceType, provider)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resources)
}
