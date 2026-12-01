FROM golang:latest

COPY ./app /go

CMD ["go", "run", "/go/cmd/main.go"]
