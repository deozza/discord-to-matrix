package usecases

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"slices"

	"github.com/deozza/discord-to-matrix/config"
	"github.com/deozza/discord-to-matrix/internal/api"
	discordModels "github.com/deozza/discord-to-matrix/internal/models/discord"
	matrixModels "github.com/deozza/discord-to-matrix/internal/models/matrix"
	models "github.com/deozza/discord-to-matrix/internal/models/system"
	"github.com/deozza/discord-to-matrix/internal/repositories"
)

type MatrixUseCases struct {
	matrixRepository *repositories.MatrixRepository
	systemRepository *repositories.SystemRepository
	logger           *slog.Logger
	config           *config.Config
}

func NewMatrixUseCases(apiClient client.ApiClient, logger slog.Logger, config config.Config) MatrixUseCases {
	matrixRepository := repositories.NewMatrixRepository(apiClient)
	systemRepository := repositories.NewSystemRepository()
	return MatrixUseCases{matrixRepository: matrixRepository, systemRepository: systemRepository, logger: &logger, config: &config}
}

func (uc *MatrixUseCases) Authenticate(username string, password string, token string) (string, error) {
	if token != "" {
		uc.logger.Info(uc.systemRepository.GetFunctionName() + " : Validating the provided token...")
		err := uc.matrixRepository.ValidateToken(token)

		if err == nil {
			uc.logger.Info("The provided token is valid")
			return token, nil
		}

	}

	uc.logger.Warn(uc.systemRepository.GetFunctionName() + " : The provided token is invalid. Trying to get a new one with the provided username and password")

	response, err := uc.matrixRepository.Login(username, password)

	if err != nil {
		uc.logger.Error(uc.systemRepository.GetFunctionName() + " : The provided username and password are invalid. Impossible to authenticate")
		return "", err
	}

	uc.logger.Info(uc.systemRepository.GetFunctionName() + " : Authentication with the provided username and password successful")

	return response.AccessToken, nil
}

func (uc *MatrixUseCases) ImportAllChannels(data map[string]discordModels.ChannelContent) error {
	for file, content := range data {
		uc.logger.Info(uc.systemRepository.GetFunctionName() + " : " + fmt.Sprintf("Working on %s", file))
		structure, err := uc.ImportChannel(content)

		if err != nil {
			return err
		}

		for _, message := range content.Messages {
			err = uc.PostMessageInRoom(structure, message)
			if err != nil {
				return err
			}
		}

		uc.logger.Info(uc.systemRepository.GetFunctionName() + " : " + fmt.Sprintf("All the message of the file %s have been uploaded to the Matrix server", file))
	}

	uc.logger.Info(uc.systemRepository.GetFunctionName() + " : " + fmt.Sprintf("All the channels have been replicated to the Matrix server"))

	return nil
}

func (uc *MatrixUseCases) ImportChannel(data discordModels.ChannelContent) (matrixRoomRelations matrixModels.RoomRelations, err error) {
	matrixRoomRelations = uc.matrixRepository.ConvertDiscordChannelToMatrixStructure(data)
	matrixRoomRelations.Guild.RoomId, err = uc.CreateRoom(matrixRoomRelations.Guild.Name, matrixRoomRelations.Guild.AliasName, true)
	if err != nil {
		uc.logger.Error(uc.systemRepository.GetFunctionName() + " : " + err.Error())
		return
	}

	os.MkdirAll("var/guilds/"+matrixRoomRelations.Guild.AliasName, 0750)

	matrixRoomRelations.Space.RoomId, err = uc.CreateRoom(matrixRoomRelations.Space.Name, matrixRoomRelations.Space.AliasName, true)
	if err != nil {
		uc.logger.Error(uc.systemRepository.GetFunctionName() + " : " + err.Error())
		return
	}

	err = uc.AddChildSpaceToParent(matrixRoomRelations.Guild, matrixRoomRelations.Space)
	if err != nil {
		return
	}
	os.MkdirAll("var/guilds/"+matrixRoomRelations.Guild.AliasName+"/"+matrixRoomRelations.Space.AliasName, 0750)

	matrixRoomRelations.Room.RoomId, err = uc.CreateRoom(matrixRoomRelations.Room.Name, matrixRoomRelations.Room.AliasName, false)
	if err != nil {
		uc.logger.Error(uc.systemRepository.GetFunctionName() + " : " + err.Error())
		return
	}

	err = uc.AddChildSpaceToParent(matrixRoomRelations.Space, matrixRoomRelations.Room)
	if err != nil {
		return
	}

	os.MkdirAll("var/guilds/"+matrixRoomRelations.Guild.AliasName+"/"+matrixRoomRelations.Space.AliasName+"/"+matrixRoomRelations.Room.AliasName, 0750)
	fmt.Println(uc.systemRepository.GetMessageLogFilePathForRoom(matrixRoomRelations))
	if _, err := os.Stat(uc.systemRepository.GetMessageLogFilePathForRoom(matrixRoomRelations)); os.IsNotExist(err) {
		defaultValue, _ := json.Marshal([]string{})
		os.WriteFile(uc.systemRepository.GetMessageLogFilePathForRoom(matrixRoomRelations), defaultValue, 0750)
	}

	os.MkdirAll("var/files", 0750)
	if _, err := os.Stat(uc.systemRepository.GetFileLogFilePath()); os.IsNotExist(err) {
		defaultValue, _ := json.Marshal(make(map[string]string))
		os.WriteFile(uc.systemRepository.GetFileLogFilePath(), defaultValue, 0750)
	}

	uc.logger.Info(uc.systemRepository.GetFunctionName()+" : "+"Structure of Discord channel %s (from guild %s) is fully replicated on the Matrix server", data.Channel.Name, data.Guild.Name)

	return
}

func (uc *MatrixUseCases) CreateRoom(name string, roomAlias string, isASpace bool) (string, error) {
	roomId, err := uc.matrixRepository.GetRoomId(roomAlias)

	if err == nil || roomId.ErrorCode == "" {
		uc.logger.Info(uc.systemRepository.GetFunctionName() + " : " + fmt.Sprintf("Room %s already exists. Id : %s", roomAlias, roomId))
		return roomId.RoomId, nil
	}

	roomId, err = uc.matrixRepository.CreateRoom(name, roomAlias, isASpace)

	if err != nil {
		uc.logger.Error(uc.systemRepository.GetFunctionName() + " : " + roomAlias + err.Error())
	}

	uc.logger.Info(fmt.Sprintf(uc.systemRepository.GetFunctionName()+" : "+"Room %s has been created. Id : %s", roomAlias, roomId.RoomId))

	return roomId.RoomId, err
}

func (uc *MatrixUseCases) AddChildSpaceToParent(parentRoom matrixModels.RoomStructure, childRoom matrixModels.RoomStructure) error {
	err := uc.matrixRepository.AddChildSpaceToParent(parentRoom, childRoom)
	if err != nil {
		uc.logger.Error(uc.systemRepository.GetFunctionName() + " : " + err.Error())
		return err
	}

	uc.logger.Info(uc.systemRepository.GetFunctionName() + " : " + fmt.Sprintf("Space %s now contains room %s.", parentRoom.AliasName, childRoom.AliasName))

	return nil
}

func (uc *MatrixUseCases) PostMessageInRoom(structure matrixModels.RoomRelations, message discordModels.Message) (err error) {
	postedMessages, err := uc.systemRepository.LoadMessageLogFile(uc.systemRepository.GetMessageLogFilePathForRoom(structure))
	if err != nil {
		uc.logger.Error(uc.systemRepository.GetFunctionName() + " : " + err.Error())
		return
	}

	if slices.Contains(postedMessages, message.Id) {
		uc.logger.Info(uc.systemRepository.GetFunctionName() + " : " + fmt.Sprintf("Text message %s has already been posted. Skipping.", message.Id))
		return
	}

	err = uc.matrixRepository.PostTextMessage(structure.Room, message)

	if err != nil {
		uc.logger.Error(uc.systemRepository.GetFunctionName() + " : " + err.Error())
		return
	}

	uc.logger.Info(uc.systemRepository.GetFunctionName() + " : " + fmt.Sprintf("Text message %s has been posted", message.Id))

	fileCounter := 0

	for _, sticker := range message.Stickers {
		err = uc.postFileOfMessageInRoom(structure.Room, sticker.SourceUrl)
		if err != nil {
			uc.logger.Error(uc.systemRepository.GetFunctionName() + " : " + err.Error())
			return
		}
		fileCounter++
	}

	for _, attachment := range message.Attachments {
		err = uc.postFileOfMessageInRoom(structure.Room, attachment.Url)
		if err != nil {
			uc.logger.Error(uc.systemRepository.GetFunctionName() + " : " + err.Error())
			return
		}
		uc.logger.Info(uc.systemRepository.GetFunctionName() + " : " + fmt.Sprintf("Text message %s has been posted", message.Id))
	}

	uc.logger.Info(uc.systemRepository.GetFunctionName() + " : " + fmt.Sprintf("Message %s has been posted with %n attached files", message.Id, fileCounter))
	uc.systemRepository.AddToMessageLogFile(uc.systemRepository.GetMessageLogFilePathForRoom(structure), message.Id)

	return
}

func (uc *MatrixUseCases) postFileOfMessageInRoom(room matrixModels.RoomStructure, path string) (err error) {
	fileUseCases := NewSystemUseCases(*uc.logger)

	fileInfos, err := fileUseCases.GetFileInfos(uc.config.Discord.BackupPath + "/" + path)
	if err != nil {
		uc.logger.Error(uc.systemRepository.GetFunctionName() + " : " + err.Error())
		return
	}

	contentUri, err := uc.getContentUriOfFile(fileInfos)

	err = uc.matrixRepository.PostFileMessage(room, fileInfos, contentUri)
	if err != nil {
		uc.logger.Error(uc.systemRepository.GetFunctionName() + " : " + err.Error())
		return
	}

	uc.logger.Info(uc.systemRepository.GetFunctionName() + " : " + fmt.Sprintf("File %s has been linked to the previous text message", path))
	return
}

func (uc *MatrixUseCases) getContentUriOfFile(fileInfos models.FileInfos) (string, error) {
	uploadedFiles, err := uc.systemRepository.LoadFileLogFile(uc.systemRepository.GetFileLogFilePath())
	if err != nil {
		return "", err
	}

	if val, ok := uploadedFiles[fileInfos.FilePath]; ok {
		uc.logger.Info(uc.systemRepository.GetFunctionName() + " : " + fmt.Sprintf("File %s has already been uploaded. Skipping directly to linking it in a message.", fileInfos.FilePath))
		return val, nil
	}

	uploadFileResponse, err := uc.uploadFile(fileInfos)

	return uploadFileResponse.ContentUri, err
}

func (uc *MatrixUseCases) uploadFile(fileInfos models.FileInfos) (*matrixModels.UploadFileResponse, error) {
	uploadFileResponse, err := uc.matrixRepository.UploadFile(fileInfos)
	if err != nil {
		uc.logger.Error(uc.systemRepository.GetFunctionName() + " : " + err.Error())
		return nil, err
	}
	uc.logger.Info(uc.systemRepository.GetFunctionName() + " : " + fmt.Sprintf("File %s has been uploaded", fileInfos.FilePath))

	uc.systemRepository.AddToFileLogFile(uc.systemRepository.GetFileLogFilePath(), fileInfos.FilePath, uploadFileResponse.ContentUri)

	return uploadFileResponse, nil

}
