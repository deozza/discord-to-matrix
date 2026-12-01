package repositories

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"

	matrixModels "github.com/deozza/discord-to-matrix/internal/models/matrix"
	systemModels "github.com/deozza/discord-to-matrix/internal/models/system"
	"github.com/gabriel-vasile/mimetype"
)

type SystemRepository struct {
}

func NewSystemRepository() *SystemRepository {
	return &SystemRepository{}
}

func (r *SystemRepository) GetFunctionName() string {
	x, _, _, _ := runtime.Caller(1)
	return fmt.Sprintf("%s()", runtime.FuncForPC(x).Name())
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

func (r *SystemRepository) GetMessageLogFilePathForRoom(structure matrixModels.RoomRelations) string {
	return "var/guilds/" + structure.Guild.AliasName + "/" + structure.Space.AliasName + "/" + structure.Room.AliasName + "/messages.json"
}

func (r *SystemRepository) GetFileLogFilePath() string {
	return "var/files/files.json"
}

func (r *SystemRepository) LoadMessageLogFile(filePath string) (decodedMessageList []string, err error) {
	savedMessageList, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	err = json.Unmarshal(savedMessageList, &decodedMessageList)

	return
}

func (r *SystemRepository) AddToMessageLogFile(filePath string, messageId string) (err error) {
	decodedMessageList, err := r.LoadMessageLogFile(filePath)
	if err != nil {
		return
	}
	decodedMessageList = append(decodedMessageList, messageId)
	encodedMessageList, err := json.Marshal(decodedMessageList)
	if err != nil {
		return
	}

	err = os.WriteFile(filePath, encodedMessageList, 0750)

	return
}

func (r *SystemRepository) LoadFileLogFile(filePath string) (decodedFileList map[string]string, err error) {
	savedUploadList, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	err = json.Unmarshal(savedUploadList, &decodedFileList)

	return
}

func (r *SystemRepository) AddToFileLogFile(filePath string, localFilePath string, contentUri string) (err error) {
	decodedUploadList, err := r.LoadFileLogFile(filePath)
	if err != nil {
		return
	}
	decodedUploadList[localFilePath] = contentUri
	encodedUploadList, err := json.Marshal(decodedUploadList)
	if err != nil {
		return
	}

	err = os.WriteFile(filePath, encodedUploadList, 0750)

	return
}
