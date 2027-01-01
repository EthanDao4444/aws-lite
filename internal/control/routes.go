package control

func (s *Server) routes() {
	s.router.HandleFunc("POST /v1/projects", s.createProject)
}