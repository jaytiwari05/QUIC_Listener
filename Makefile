.PHONY: all server implant clean

all: server implant

server:
	go build -o bin/server.exe ./server/

implant:
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/implant.exe ./implant/

clean:
	rm -rf bin/
