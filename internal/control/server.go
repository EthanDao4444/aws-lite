package control

import (
    "crypto/rand"
    "encoding/json"
    "net/http"
    "sync"
)

type Principal struct {
    TenantID string
}

type projectKey struct {
    tenantID    string
    projectName ProjectName
}

type Server struct {
    projects       map[string]Project
    projectsByName map[projectKey]string
    mu             sync.Mutex
    principal      Principal
    router         *http.ServeMux
}

func NewServer(principal Principal) *Server {
    srv := &Server{
        projects:       make(map[string]Project),
        projectsByName: make(map[projectKey]string),
        principal:      principal,
        router:         http.NewServeMux(),
    }

    srv.routes()

    return srv
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("X-Request-ID", rand.Text())

    s.router.ServeHTTP(w, r)
}

func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
    var req CreateProjectRequest

    err := json.NewDecoder(r.Body).Decode(&req)
    if err != nil {
        writeError(w, http.StatusBadRequest, "InvalidField", "Invalid request body")
        return
    }

    name, err := NewProjectName(req.Name)
    if err != nil {
        writeError(w, http.StatusBadRequest, "InvalidField", "Invalid project name")
        return
    }

    key := projectKey{
        tenantID:    s.principal.TenantID,
        projectName: name,
    }

    project := Project{
        ID:         rand.Text(),
        Tenant:     s.principal.TenantID,
        Name:       name,
        Generation: "1",
    }

    s.mu.Lock()

    if _, exists := s.projectsByName[key]; exists {
        s.mu.Unlock()
        writeError(w, http.StatusConflict, "AlreadyExists", "Project already exists")
        return
    }

    s.projects[project.ID] = project
    s.projectsByName[key] = project.ID

    s.mu.Unlock()

    writeJSON(w, http.StatusCreated, project)
}