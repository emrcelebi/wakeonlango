BINARY_NAME=WakeOnLan

all: build

build:
	go build -o $(BINARY_NAME) .

run:
	go run .

deps:
	sudo apt-get update
	sudo apt-get install -y build-essential libgl1-mesa-dev xorg-dev

clean:
	go clean
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME).exe

package-linux:
	fyne package -os linux -icon icon.png

package-windows:
	fyne package -os windows -icon icon.png
