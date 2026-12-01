package repositories

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"net/http"
	"net/url"
	"os"

	client "github.com/deozza/discord-to-matrix/internal/api"
	discordModels "github.com/deozza/discord-to-matrix/internal/models/discord"
	matrixModels "github.com/deozza/discord-to-matrix/internal/models/matrix"
	systemModels "github.com/deozza/discord-to-matrix/internal/models/system"
)

type MatrixRepository struct {
	apiClient *client.ApiClient
}

func NewMatrixRepository(apiClient client.ApiClient) *MatrixRepository {
	return &MatrixRepository{apiClient: &apiClient}
}

func (r *MatrixRepository) ValidateToken(token string) error {
	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + token,
	}

	statusCode, _, err := r.apiClient.SendRequest(http.MethodGet, fmt.Sprintf("%s%s", r.apiClient.BaseURL, "/_matrix/client/v3/account/whoami"), bytes.NewBuffer(nil), headers)

	if err != nil {
		return err
	}

	if statusCode != 200 {
		return fmt.Errorf("token is invalid")
	}

	return nil
}

func (r *MatrixRepository) Login(username string, password string) (*matrixModels.LoginResponse, error) {
	loginResponse := matrixModels.LoginResponse{}

	payload := matrixModels.BuildLoginPayload(username, password)
	jsonData, _ := json.Marshal(payload)

	_, res, err := r.apiClient.SendRequest(http.MethodPost, fmt.Sprintf("%s%s", r.apiClient.BaseURL, "/_matrix/client/v3/login"), bytes.NewBuffer(jsonData), map[string]string{"Content-Type": "application/json"})

	if err != nil {
		return nil, err
	}

	if err = json.Unmarshal(res, &loginResponse); err != nil {
		return nil, err
	}

	return &loginResponse, nil
}

func (r *MatrixRepository) ConvertDiscordChannelToMatrixStructure(channel discordModels.ChannelContent) matrixModels.RoomRelations {
	return matrixModels.BuildRoomRelations(channel)
}

func (r *MatrixRepository) GetRoomId(aliasName string) (*matrixModels.RoomIdResponse, error) {
	getRoomIdResponse := matrixModels.RoomIdResponse{}

	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + r.apiClient.Token,
	}

	endpoint := "/_matrix/client/v3/directory/room/"
	queryParameter := url.QueryEscape(fmt.Sprintf("#%s:%s", aliasName, r.apiClient.BaseURL))
	fullEndpoint := fmt.Sprintf("%s%s%s", r.apiClient.BaseURL, endpoint, queryParameter)

	statusCode, res, err := r.apiClient.SendRequest(http.MethodGet, fullEndpoint, bytes.NewBuffer(nil), headers)

	if err != nil {
		return nil, err
	}

	if err = json.Unmarshal(res, &getRoomIdResponse); err != nil {
		return nil, err
	}

	if statusCode != 200 {
		return &getRoomIdResponse, errors.New("Room with alias not found")
	}

	return &getRoomIdResponse, nil
}

func (r *MatrixRepository) CreateRoom(roomStructure matrixModels.RoomStructure, isASpace bool) (*matrixModels.RoomIdResponse, error) {
	createRoomResponse := matrixModels.RoomIdResponse{}

	roomType := ""
	if isASpace == true {
		roomType = "m.space"
	}

	jsonData, err := json.Marshal(matrixModels.BuildCreateRoomPayload(roomType, roomStructure))
	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + r.apiClient.Token,
	}

	statusCode, res, err := r.apiClient.SendRequest(http.MethodPost, fmt.Sprintf("%s%s", r.apiClient.BaseURL, "/_matrix/client/v3/createRoom"), bytes.NewBuffer(jsonData), headers)

	if err != nil {
		return nil, err
	}

	if err = json.Unmarshal(res, &createRoomResponse); err != nil {
		return nil, err
	}

	if statusCode != 200 {
		return nil, errors.New(createRoomResponse.Error)
	}

	return &createRoomResponse, nil
}

func (r *MatrixRepository) AddChildSpaceToParent(parentRoom matrixModels.RoomStructure, childRoom matrixModels.RoomStructure) error {
	addChildSpaceToParentResponse := matrixModels.AddChildSpaceToParentResponse{}

	jsonData, err := json.Marshal(matrixModels.BuildAddChildSpaceToParentPayload(r.apiClient.BaseURL))

	url := fmt.Sprintf("%s%s%s%s%s", r.apiClient.BaseURL, "/_matrix/client/v3/rooms/", url.QueryEscape(parentRoom.RoomId), "/state/m.space.child/", url.QueryEscape(childRoom.RoomId))

	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + r.apiClient.Token,
	}
	statusCode, res, err := r.apiClient.SendRequest(http.MethodPut, url, bytes.NewBuffer(jsonData), headers)

	if err != nil {
		return err
	}

	if err = json.Unmarshal(res, &addChildSpaceToParentResponse); err != nil {
		return err
	}

	if statusCode != 200 {
		return errors.New(addChildSpaceToParentResponse.Error)
	}

	return nil
}

func (r *MatrixRepository) PostTextMessage(room matrixModels.RoomStructure, message discordModels.Message) (err error) {
	textMessageResponse := matrixModels.StandardResponse{}

	jsonData, err := json.Marshal(matrixModels.BuildTextMessagePayload(message))

	url := fmt.Sprintf("%s%s%s%s%s", r.apiClient.BaseURL, "/_matrix/client/v3/rooms/", url.QueryEscape(room.RoomId), "/send/m.room.message/", uuid.New().String())

	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + r.apiClient.Token,
	}
	statusCode, res, err := r.apiClient.SendRequest(http.MethodPut, url, bytes.NewBuffer(jsonData), headers)

	if err != nil {
		return err
	}

	if err = json.Unmarshal(res, &textMessageResponse); err != nil {
		return err
	}
	if statusCode != 200 {
		return errors.New(textMessageResponse.Error)
	}

	return
}

func (r *MatrixRepository) UploadFile(fileInfos systemModels.FileInfos) (*matrixModels.UploadFileResponse, error) {
	uploadFileResponse := matrixModels.UploadFileResponse{}
	payload, err := os.Open(fileInfos.FilePath)

	url := fmt.Sprintf("%s%s", r.apiClient.BaseURL, "/_matrix/media/v3/upload?filename"+fileInfos.FileName)

	headers := map[string]string{
		"Content-Type":  fileInfos.Mimetype,
		"Authorization": "Bearer " + r.apiClient.Token,
	}
	statusCode, res, err := r.apiClient.SendRequest(http.MethodPost, url, payload, headers)

	if err != nil {
		return nil, err
	}

	if err = json.Unmarshal(res, &uploadFileResponse); err != nil {
		return nil, err
	}

	if statusCode != 200 {
		return nil, errors.New(uploadFileResponse.Error)
	}

	return &uploadFileResponse, nil
}

func (r *MatrixRepository) PostFileMessage(room matrixModels.RoomStructure, fileInfos systemModels.FileInfos, contentUri string) (err error) {
	fileMessageResponse := matrixModels.StandardResponse{}

	jsonData, err := json.Marshal(matrixModels.BuildFileMessagePayload(fileInfos, contentUri))

	url := fmt.Sprintf("%s%s%s%s%s", r.apiClient.BaseURL, "/_matrix/client/v3/rooms/", url.QueryEscape(room.RoomId), "/send/m.room.message/", uuid.New().String())

	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + r.apiClient.Token,
	}
	statusCode, res, err := r.apiClient.SendRequest(http.MethodPut, url, bytes.NewBuffer(jsonData), headers)

	if err != nil {
		return err
	}

	if err = json.Unmarshal(res, &fileMessageResponse); err != nil {
		return err
	}
	if statusCode != 200 {
		return errors.New(fileMessageResponse.Error)
	}

	return
}
