package usecases

import (
	"log/slog"

	"github.com/deozza/discord-to-matrix/internal/api"
	models "github.com/deozza/discord-to-matrix/internal/models/discord"
	"github.com/deozza/discord-to-matrix/internal/repositories"
)

type DiscordUseCases struct {
	repo   *repositories.DiscordRepository
	logger *slog.Logger
}

func NewDiscordUseCases(apiClient client.ApiClient, logger slog.Logger) DiscordUseCases {
	repo := repositories.NewDiscordRepository()
	return DiscordUseCases{repo: repo, logger: &logger}
}

func (uc *DiscordUseCases) GetBackupData(path string) (filesData map[string]models.ChannelContent, err error) {
	files, err := uc.repo.GetListOfBackupFiles(path)
	if err != nil {
		return
	}

	filesData = make(map[string]models.ChannelContent)
	for _, file := range files {
		filesData[file] = uc.repo.GetDecodedFileContent(file)
	}

	return
}
