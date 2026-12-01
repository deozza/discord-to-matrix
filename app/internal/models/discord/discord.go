package models

type ChannelContent struct {
	Guild    guild     `json:"guild"`
	Channel  channel   `json:"channel"`
	Messages []Message `json:"messages"`
}

type channel struct {
	Category string `json:"category"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Topic    string `json:"topic"`
}

type guild struct {
	Name string `json:"name"`
}

type author struct {
	Name     string `json:"name"`
	Nickname string `json:"nickname"`
}

type sticker struct {
	SourceUrl string `json:"sourceUrl"`
	Name      string `json:"name"`
}

type attachment struct {
	Url           string `json:"url"`
	FileName      string `json:"fileName"`
	FileSizeBytes int    `json:"fileSizeBytes"`
}

type Message struct {
	Id              string       `json:"id"`
	Timestamp       string       `json:"timestamp"`
	TimestampEdited string       `json:"timestampEdited"`
	Author          author       `json:"author"`
	Content         string       `json:"content"`
	Stickers        []sticker    `json:"stickers"`
	Attachments     []attachment `json:"attachments"`
}
