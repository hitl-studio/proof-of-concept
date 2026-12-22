package core

import (
	"poc/internal/core/config"
	"poc/internal/core/git"
	"poc/internal/core/l10n"
	"poc/internal/core/logger"
)

type Logger = logger.Component
type L10n = l10n.Component
type Git = git.Manager
type Config = config.Component
