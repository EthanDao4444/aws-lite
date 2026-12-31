package control

import (
	"net/http"
	"sync"
)

type Principal struct {
	tenantID string
}

type ProjectKey struct {
	tenantID    string
	projectName ProjectName
}
type Server struct {
	projects       map[string]Project     // maps ID to Projects
	projectsByName map[ProjectKey]string // maps project composite key to ID
	mu             sync.Mutex
	principal      Principal
	router         *http.ServeMux
}
