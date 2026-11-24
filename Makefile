SRC=cmd/main.go

DST_DIR=bin
DST=$(DST_DIR)/firmas

PORT=8080

.PHONY: build vet run clean

build:
	mkdir -p $(DST_DIR)
	go build -o $(DST) $(SRC)

vet:
	go vet ./...

run: build
	./$(DST) -port $(PORT)

clean:
	rm -f $(DST)
