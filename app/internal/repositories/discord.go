package repositories

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	discordModels "github.com/deozza/discord-to-matrix/internal/models/discord"
)

type DiscordRepository struct {
}

func NewDiscordRepository() *DiscordRepository {
	return &DiscordRepository{}
}

func (r *DiscordRepository) GetListOfBackupFiles(path string) (files []string, err error) {
	var backupFilePath strings.Builder
	backupFilePath.WriteString(path)
	backupFilePath.WriteString("/*.json")

	files, err = filepath.Glob(backupFilePath.String())
	if err != nil {
		return
	}

	return
}

func (r *DiscordRepository) GetDecodedFileContent(filePath string) (decodedFileContent discordModels.ChannelContent) {
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}

	if err := json.Unmarshal(fileContent, &decodedFileContent); err != nil {
		panic(err)
	}

	return
}
