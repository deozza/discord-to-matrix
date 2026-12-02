FROM golang:latest

ARG DISCORD_BACKUP_DIR
ENV DISCORD_BACKUP_DIR ${DISCORD_BACKUP_DIR}

COPY ./app /go
COPY ${DISCORD_BACKUP_DIR} /go/var/discordBackup

CMD ["go", "run", "/go/cmd/main.go"]
