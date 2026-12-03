build:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/myapp.exe .
	CGO_ENABLED=0 GOOS=linux  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/myapp-linux .
	GOOS=darwin GOARCH=arm64   go build -trimpath -ldflags="-s -w" -o dist/myapp-darwin-arm64 .
	GOOS=darwin GOARCH=amd64   go build -trimpath -ldflags="-s -w" -o dist/myapp-darwin-amd64 .
	lipo -create -output dist/myapp-darwin-universal dist/myapp-darwin-arm64 dist/myapp-darwin-amd64   