package tree

import "poc/internal/service/services"

type Container interface {
	MakeVirtualTreeService() services.VirtualTree
}

type UseCase struct {
	Container Container
}
