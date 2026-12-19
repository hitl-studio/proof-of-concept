package acp

import (
	"errors"
	"sync"

	"poc/internal/core/acp"
	"poc/internal/data/mappers"
)

var (
	ErrClientAlreadyStarted = errors.New("ACP client is already started")
	ErrClientNotStarted     = errors.New("ACP client is not started")
)

type Container interface {
	MakeAcpClient() (*acp.Client, error)
	MakeACPMapper() mappers.ACP
}

type Service struct {
	Container Container

	mutex  sync.Mutex
	client *acp.Client
}
