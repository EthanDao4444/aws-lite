package control

import "regexp"

var projectNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,47}$`)

type ProjectName string

type Generation string

type CreateProjectRequest struct {
    Name string `json:"name"`
}

type Project struct {
    ID         string      `json:"id"`
    Tenant     string      `json:"tenant"`
    Name       ProjectName `json:"name"`
    Generation Generation  `json:"generation"`
}

func NewProjectName(name string) (ProjectName, error) {
    if !projectNamePattern.MatchString(name) {
        return "", ErrInvalidProjectName
    }

    return ProjectName(name), nil
}