package control

import (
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
	projects       map[string]Project     // maps ID to Projects
	projectsByName map[projectKey]string // maps project composite key to ID
	mu             sync.Mutex
	principal      Principal
	router         *http.ServeMux
}

func NewServer(principal Principal) *Server {
	srv := &Server{
		projects: make(map[string]Project),
		projectsByName: make(map[projectKey]string),
		principal: principal,
		router: http.NewServeMux(),
	}
	
	return srv
}