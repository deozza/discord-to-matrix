FROM golang:latest

COPY ./app /go

WORKDIR /go

CMD ["go", "run", "cmd/main.go"]
