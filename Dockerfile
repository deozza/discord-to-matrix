FROM golang:latest

COPY --from=tyrrrz/discordchatexporter /opt/app /usr/local/bin/discordchatexporter
COPY ./app /go

COPY entrypoint.sh /go
ENTRYPOINT ["/go/entrypoint.sh"]
