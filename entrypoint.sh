#!/bin/sh
cd /usr/local/bin/discordchatexporter
ls -la
./DiscordChatExporter.Cli

go run /go/cmd/main.go
