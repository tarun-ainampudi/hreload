rmdir /s /q .\project\bin
go build -o hotreload.exe . || exit /b
hotreload --root ./project --build "go build -o ./bin/server.exe ./cmd/server" --exec "./bin/server.exe"
pause