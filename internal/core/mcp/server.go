package mcp

import (
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Container interface {
	MakeMcpRouter() Router
}

type Config struct {
	Address        string
	EndpointPath   string
	Implementation *mcp.Implementation
	ServerOptions  *mcp.ServerOptions
	HTTPOptions    *mcp.StreamableHTTPOptions
}

type Server struct {
	httpServer *http.Server
	url        string
	router     Router

	done     chan struct{}
	serveErr error
}

func (s *Server) URL() string {
	return s.url
}
