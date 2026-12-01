package usecases

import (
	"log/slog"

	models "github.com/deozza/discord-to-matrix/internal/models/system"
	"github.com/deozza/discord-to-matrix/internal/repositories"
)

type SystemUseCases struct {
	repo   *repositories.SystemRepository
	logger *slog.Logger
}

func NewSystemUseCases(logger slog.Logger) SystemUseCases {
	repo := repositories.NewSystemRepository()
	return SystemUseCases{repo: repo, logger: &logger}
}

func (uc *SystemUseCases) GetFileInfos(path string) (models.FileInfos, error) {
	fileInfos, err := uc.repo.GetFileInfos(path)

	if err != nil {
		uc.logger.Error(err.Error())
		return fileInfos, err
	}

	return fileInfos, err
}
