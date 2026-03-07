#!/bin/bash
set -e

rm -rf ./project/bin

go build -buildvcs=false -o hotreload .

./hotreload --root ./project --build "go build -buildvcs=false -o ./bin/server ./cmd/server" --exec ./bin/server

read -p "Press enter to continue..."
