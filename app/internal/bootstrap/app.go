package bootstrap

import (
	"log/slog"
	"os"

	"github.com/deozza/discord-to-matrix/config"
	"github.com/deozza/discord-to-matrix/internal/api"
	"github.com/deozza/discord-to-matrix/internal/useCases"
)

type App struct {
	Logger    *slog.Logger
	Config    *config.Config
	ApiClient *client.ApiClient
}

func Boot() (a App, err error) {
	a.Logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
	loadedConfig, err := config.LoadConfig()

	if err != nil {
		return
	}

	a.Config = &loadedConfig

	a.ApiClient = client.GetApiClient(a.Config.Matrix.Server)
	return
}

func (a *App) Run() (err error) {
	matrixUc := usecases.NewMatrixUseCases(*a.ApiClient, *a.Logger)
	token, err := matrixUc.Authenticate(a.Config.Matrix.Username, a.Config.Matrix.Password, a.Config.Matrix.Token)
	if err != nil {
		return
	}

	a.Config.Matrix.Token = token

	discordUc := usecases.NewDiscordUseCases(*a.ApiClient, *a.Logger)
	filesContent, err := discordUc.GetBackupData(a.Config.Discord.BackupPath)

	if err != nil {
		return
	}

	err = matrixUc.ImportAllChannels(filesContent)

	return nil
}
