# build

cd apps/echo-go
go mod tidy
go build -o echo.exe
.\echo.exe
