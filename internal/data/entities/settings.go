package entities

import "poc/internal/domain/models"

// Settings contains one encoded application configuration stored under its
// domain key.
type Settings struct {
	Key   models.SettingKeyType
	Value []byte
}
