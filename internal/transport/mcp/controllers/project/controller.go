package project

import (
	"poc/internal/data/formatters"
	"poc/internal/service/services"
)

type Container interface {
	MakeProjectService() (*services.Project, error)
	MakeProjectFormatter() formatters.Project
}

type Controller struct {
	Container Container
}
