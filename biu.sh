#! /bin/zsh
echo "[INFO]: Building... GOOS=linux GOARCH=amd64"
GOOS=linux GOARCH=amd64 go build -o ./bin/mini-container ./cmd/