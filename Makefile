build:
	# Apple Silicon
	CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/GoFlux-arm64 ./cmd

	# Intel
	CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/GoFlux-amd64 ./cmd

	# Merge
	lipo -create -output dist/GoFlux dist/GoFlux-arm64 dist/GoFlux-amd64