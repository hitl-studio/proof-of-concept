package acp

import (
	"poc/internal/data/mappers"
	"poc/internal/domain/repositories"
	"poc/internal/service/services/acp"
)

type Container interface {
	MakeACPService() *acp.Service
	MakeSettingsMapper() mappers.Settings
	MakeSettingsRepository() repositories.Settings
}

type UseCase struct {
	Container Container
}
