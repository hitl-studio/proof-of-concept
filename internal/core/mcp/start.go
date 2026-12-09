package mcp

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func StartServer(
	ctx context.Context,
	container Container,
	config Config,
) (*Server, error) {

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if config.Implementation == nil {
		return nil, errors.New("mcp server implementation is nil")
	}

	if config.Address == "" {
		config.Address = "127.0.0.1:0"
	}
	if config.EndpointPath == "" {
		config.EndpointPath = "/mcp"
	}
	if !strings.HasPrefix(config.EndpointPath, "/") {
		return nil, fmt.Errorf(
			"mcp endpoint path must start with '/': %q",
			config.EndpointPath,
		)
	}

	mcpServer := mcp.NewServer(
		config.Implementation,
		config.ServerOptions,
	)

	mcpRouter := container.MakeMcpRouter()
	mcpRouter.RegisterTools(mcpServer)

	handler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server {
			return mcpServer
		},
		config.HTTPOptions,
	)

	httpRouter := http.NewServeMux()
	httpRouter.Handle(config.EndpointPath, handler)

	listener, err := net.Listen("tcp", config.Address)
	if err != nil {
		return nil, fmt.Errorf("listen for mcp connections: %w", err)
	}

	httpServer := &http.Server{
		Handler: httpRouter,
		BaseContext: func(net.Listener) context.Context {
			return ctx
		},
	}

	server := &Server{
		httpServer: httpServer,
		url:        "http://" + listener.Addr().String() + config.EndpointPath,
		router:     mcpRouter,
		done:       make(chan struct{}),
	}

	go server.serve(listener)
	go server.shutdownOnContext(ctx)

	return server, nil
}

func (s *Server) serve(listener net.Listener) {
	defer close(s.done)

	err := s.httpServer.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}

	s.serveErr = err
}
