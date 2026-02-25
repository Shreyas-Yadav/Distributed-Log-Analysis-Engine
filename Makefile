all: bin/laclient bin/laserver

bin/laclient: client/laclient.go messages/message_handler.go
	go build -o bin/laclient ./client/

bin/laserver: server/laserver.go messages/message_handler.go
	go build -o bin/laserver ./server/

clean:
	rm -rf bin/{laclient,laserver}
