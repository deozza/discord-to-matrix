package usecases

import (
	"fmt"
	"log/slog"

	"github.com/deozza/discord-to-matrix/internal/api"
	discordModels "github.com/deozza/discord-to-matrix/internal/models/discord"
	matrixModels "github.com/deozza/discord-to-matrix/internal/models/matrix"
	"github.com/deozza/discord-to-matrix/internal/repositories"
)

type MatrixUseCases struct {
	repo   *repositories.MatrixRepository
	logger *slog.Logger
}

func NewMatrixUseCases(apiClient client.ApiClient, logger slog.Logger) MatrixUseCases {
	repo := repositories.NewMatrixRepository(apiClient)
	return MatrixUseCases{repo: repo, logger: &logger}
}

func (uc *MatrixUseCases) Authenticate(username string, password string, token string) (string, error) {
	if token != "" {
		uc.logger.Info("Validating the provided token...")
		err := uc.repo.ValidateToken(token)

		if err == nil {
			uc.logger.Info("The provided token is valid")
			return token, nil
		}

	}
	uc.logger.Warn("The provided token is invalid. Trying to get a new one with the provided username and password")

	response, err := uc.repo.Login(username, password)

	if err != nil {
		uc.logger.Error("The provided username and password are invalid. Impossible to authenticate")
		return "", err
	}

	uc.logger.Info("Authentication with the provided username and password successful")

	return response.AccessToken, nil
}

func (uc *MatrixUseCases) ImportAllChannels(data map[string]discordModels.ChannelContent) error {
	for file, content := range data {
		uc.logger.Info(fmt.Sprintf("Working on %s", file))
		structure, err := uc.ImportChannel(content)

		for _, message := range content.Messages {
			err = uc.PostMessageInRoom(structure.Room, message)
			if err != nil {
				return err
			}
		}

		if err != nil {
			return err
		}
	}

	return nil
}

func (uc *MatrixUseCases) ImportChannel(data discordModels.ChannelContent) (matrixRoomRelations matrixModels.RoomRelations, err error) {
	matrixRoomRelations = uc.repo.ConvertDiscordChannelToMatrixStructure(data)
	matrixRoomRelations.Guild.RoomId, err = uc.CreateRoom(matrixRoomRelations.Guild.Name, matrixRoomRelations.Guild.AliasName, true)
	if err != nil {
		uc.logger.Error(err.Error())
		return
	}

	matrixRoomRelations.Space.RoomId, err = uc.CreateRoom(matrixRoomRelations.Space.Name, matrixRoomRelations.Space.AliasName, true)
	if err != nil {
		uc.logger.Error(err.Error())
		return
	}

	err = uc.repo.AddChildSpaceToParent(matrixRoomRelations.Guild, matrixRoomRelations.Space)
	if err != nil {
		uc.logger.Error(err.Error())
		return
	}

	matrixRoomRelations.Room.RoomId, err = uc.CreateRoom(matrixRoomRelations.Room.Name, matrixRoomRelations.Room.AliasName, false)
	if err != nil {
		uc.logger.Error(err.Error())
		return
	}

	err = uc.repo.AddChildSpaceToParent(matrixRoomRelations.Space, matrixRoomRelations.Room)
	if err != nil {
		uc.logger.Error(err.Error())
		return
	}

	return
}

func (uc *MatrixUseCases) CreateRoom(name string, roomAlias string, isASpace bool) (string, error) {
	roomId, err := uc.repo.GetRoomId(roomAlias)

	if err != nil {
		uc.logger.Info(fmt.Sprintf("Room %s already exists", roomAlias))
		return roomId.RoomId, nil
	}

	roomId, err = uc.repo.CreateRoom(name, roomAlias, isASpace)

	if err != nil {
		uc.logger.Error(err.Error())
	}

	return roomId.RoomId, err
}

func (uc *MatrixUseCases) PostMessageInRoom(room matrixModels.RoomStructure, message discordModels.Message) error {
	err := uc.repo.PostTextMessage(room, message)

	if err != nil {
		return err
	}

	for _, sticker := range message.Stickers {

		uc.postFileOfMessageInRoom(room, sticker.SourceUrl)
	}

	for _, attachment := range message.Attachments {
		uc.postFileOfMessageInRoom(room, attachment.Url)
	}

	return err
}

func (uc *MatrixUseCases) postFileOfMessageInRoom(room matrixModels.RoomStructure, path string) (err error) {
	fileUseCases := NewSystemUseCases(*uc.logger)

	fileInfos, err := fileUseCases.GetFileInfos(path)
	if err != nil {
		return
	}
	uploadFileResponse, err := uc.repo.UploadFile(room, fileInfos)
	if err != nil {
		return
	}

	err = uc.repo.PostFileMessage(room, fileInfos, uploadFileResponse.ContentUri)
	if err != nil {
		return
	}

	return
}
