package server

import (
	"poc/internal/transport/mcp/controllers"
)

type Container interface {
	MakeMcpRegistryController() controllers.Registry
	MakeMcpProjectController() controllers.Project
	MakeMcpGraphController() controllers.Graph
}

type Router struct {
	Container Container
}
