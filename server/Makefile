
.PHONY: init
init:
	mkdir -p .build docs

.PHONY: build-swagger-docs
build-swagger-docs:
	swag init -g main.go -o docs/swagger

.PHONY: build-go
build-go: build-swagger-docs
	go build -o .build/metrics-platform-server ./

.PHONY: run
run: build-go
	go run ./main.go

.PHONY: test
test:
	go test -v ./internal/... -count=1

.PHONY: clean
clean:
	rm -rf .build
	rm -rf docs/