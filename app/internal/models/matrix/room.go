package models

import (
	"fmt"
	"strings"

	discordModels "github.com/deozza/discord-to-matrix/internal/models/discord"
	systemModels "github.com/deozza/discord-to-matrix/internal/models/system"
)

type RoomRelations struct {
	Guild RoomStructure
	Space RoomStructure
	Room  RoomStructure
}

type RoomStructure struct {
	Name      string
	AliasName string
	RoomId    string
	Topic     string
}

type RoomIdResponse struct {
	RoomId string `json:"room_id"`
	StandardResponse
}

type CreateRoomPayload struct {
	CreationContent creationContent `json:"creation_content"`
	Name            string          `json:"name"`
	Preset          string          `json:"preset"`
	RoomAliasName   string          `json:"room_alias_name"`
	Topic           string          `json:"topic"`
}

type creationContent struct {
	MFederate bool   `json:"m.federate"`
	Type      string `json:"type"`
}

type AddChildSpaceToParentPayload struct {
	Via       []string `json:"via"`
	Suggested bool     `json:"sugggested"`
}

type AddChildSpaceToParentResponse struct {
	StandardResponse
}

type TextMessagePayload struct {
	Body        string `json:"body"`
	MessageType string `json:"msgtype"`
}

type StandardResponse struct {
	Error     string `json:"error"`
	ErrorCode string `json:"errcode"`
}

type matrixFileInfos struct {
	Mimetype string `json:"mimetype"`
	Size     int64  `json:"size"`
}

type FileMessagePayload struct {
	Body        string          `json:"body"`
	Url         string          `json:"url"`
	Info        matrixFileInfos `json:"info"`
	MessageType string          `json:"msgtype"`
}

type UploadFileResponse struct {
	StandardResponse
	ContentUri string `json:"content_uri"`
}

func BuildRoomRelations(channelContent discordModels.ChannelContent) RoomRelations {
	return RoomRelations{
		Guild: RoomStructure{
			Name:      channelContent.Guild.Name,
			AliasName: getNormalizedRoomName(channelContent.Guild.Name),
		},
		Space: RoomStructure{
			Name:      channelContent.Channel.Category,
			AliasName: getNormalizedRoomName(channelContent.Channel.Category),
		},
		Room: RoomStructure{
			Name:      channelContent.Channel.Name,
			AliasName: getNormalizedRoomName(channelContent.Channel.Name),
			Topic:     channelContent.Channel.Topic,
		},
	}
}

func BuildCreateRoomPayload(roomType string, roomStructure RoomStructure) CreateRoomPayload {
	return CreateRoomPayload{
		CreationContent: creationContent{
			MFederate: false,
			Type:      roomType,
		},
		Name:          roomStructure.Name,
		Preset:        "private_chat",
		RoomAliasName: roomStructure.AliasName,
		Topic:         roomStructure.Topic,
	}
}

func BuildAddChildSpaceToParentPayload(server string) AddChildSpaceToParentPayload {
	return AddChildSpaceToParentPayload{
		Via:       []string{server},
		Suggested: true,
	}
}

func BuildTextMessagePayload(message discordModels.Message) TextMessagePayload {
	contentTemplate := "[%s][%s][%s] : %s"
	postedTime := message.Timestamp

	if message.TimestampEdited != "" {
		postedTime = message.TimestampEdited
	}

	content := fmt.Sprintf(contentTemplate, postedTime, message.Author.Name, message.Author.Nickname, message.Content)
	return TextMessagePayload{
		Body:        content,
		MessageType: "m.text",
	}
}

func BuildFileMessagePayload(fileInfos systemModels.FileInfos, contentUri string) FileMessagePayload {
	msgType := "m.file"

	if strings.Contains(fileInfos.Mimetype, "image") {
		msgType = "m.image"
	}
	if strings.Contains(fileInfos.Mimetype, "audio") {
		msgType = "m.audio"
	}
	if strings.Contains(fileInfos.Mimetype, "video") {
		msgType = "m.video"
	}

	return FileMessagePayload{
		Body:        fileInfos.FileName,
		Url:         contentUri,
		MessageType: msgType,
		Info: matrixFileInfos{
			Mimetype: fileInfos.Mimetype,
			Size:     fileInfos.Size,
		},
	}
}

func getNormalizedRoomName(name string) (normalized string) {
	normalized = strings.ReplaceAll(name, "/[^a-zA-Z0-9_ -]/s", " ")
	normalized = strings.TrimSpace(normalized)
	normalized = strings.ReplaceAll(normalized, " ", "-")

	return strings.ToLower(normalized)
}
