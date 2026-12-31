package control

type ProjectName string
type Generation string

type CreateProjectRequest struct {
	Name ProjectName `json:"name"`
}

type Project struct {
	ID         string      `json:"id"`
	Tenant     string      `json:"tenant"`
	Name       ProjectName `json:"name"`
	Generation Generation  `json:"generation"`
}
