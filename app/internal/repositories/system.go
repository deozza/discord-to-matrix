package repositories

import (
	"os"

	systemModels "github.com/deozza/discord-to-matrix/internal/models/system"
	"github.com/gabriel-vasile/mimetype"
)

type SystemRepository struct {
}

func NewSystemRepository() *SystemRepository {
	return &SystemRepository{}
}

func (r *SystemRepository) GetFileInfos(filePath string) (systemModels.FileInfos, error) {
	localFileInfos := systemModels.FileInfos{}

	fileInfos, err := os.Stat(filePath)
	if err != nil {
		return localFileInfos, err
	}

	localFileInfos.FileName = fileInfos.Name()
	localFileInfos.Size = fileInfos.Size()
	localFileInfos.FilePath = filePath
	mtype, err := mimetype.DetectFile(filePath)

	if err != nil {
		return localFileInfos, err
	}

	localFileInfos.Mimetype = mtype.String()

	return localFileInfos, nil

}
