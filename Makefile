build:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/GoFlux.exe .
	CGO_ENABLED=0 GOOS=linux  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/GoFlux-linux .
	GOOS=darwin GOARCH=arm64   go build -trimpath -ldflags="-s -w" -o dist/GoFlux-darwin-arm64 .
	GOOS=darwin GOARCH=amd64   go build -trimpath -ldflags="-s -w" -o dist/GoFlux-darwin-amd64 .
	lipo -create -output dist/GoFlux-darwin-universal dist/GoFlux-darwin-arm64 dist/GoFlux-darwin-amd64   