BINARY_NAME=niftytop
DIST_DIR=dist
SOURCE_FILES=$(wildcard *.go)

# Default target
all: build

build:
	@mkdir -p $(DIST_DIR)
	go build -o $(DIST_DIR)/$(BINARY_NAME) $(SOURCE_FILES)

run: build
	$(DIST_DIR)/$(BINARY_NAME)

clean:
	rm -rf $(DIST_DIR)

.PHONY: all build run clean