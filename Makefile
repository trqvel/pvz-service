BINARY_SERVER   = pvz-server
BINARY_WORKER   = outbox-worker
BINARY_NOTIFIER = notifier

MAIN_SERVER = ./cmd/pvz
MAIN_WORKER = ./cmd/worker
MAIN_NOTIF  = ./cmd/notifier

PROTO_DIR   = $(CURDIR)/api/proto
API_DIR     = $(CURDIR)/api/gen
SWAGGER_DIR = $(CURDIR)/api/swagger

MIGRATIONS_DIR = $(CURDIR)/migrations

IS_CMD := $(findstring cmd.exe,$(SHELL))

.PHONY: all update build build-all build-worker build-notifier \
        run run-server run-worker run-notifier \
        clean proto proto-deps proto-gen dirs download-protos download-swagger-ui \
        migrate-up migrate-down test coverage

all: update build-all

update:
	go mod tidy

build:
	go build -o $(BINARY_SERVER) $(MAIN_SERVER)

build-worker:
	go build -o $(BINARY_WORKER) $(MAIN_WORKER)

build-notifier:
	go build -o $(BINARY_NOTIFIER) $(MAIN_NOTIF)

build-all: build build-worker build-notifier

run: run-server
run-server: build
	./$(BINARY_SERVER)

run-worker: build-worker
	./$(BINARY_WORKER)

run-notifier: build-notifier
	./$(BINARY_NOTIFIER)

proto-deps:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest
	go install github.com/envoyproxy/protoc-gen-validate@latest
	go get google.golang.org/grpc@v1.66.0
	go get github.com/grpc-ecosystem/grpc-gateway/v2@v2.16.0
	go get github.com/envoyproxy/protoc-gen-validate@v1.2.1
	go mod edit -replace=google.golang.org/genproto=google.golang.org/genproto@v0.0.0-20230526161137-0005af68ea54

dirs:
ifeq ($(IS_CMD),cmd.exe)
	cmd /C "if not exist \"$(PROTO_DIR)\validate\"   mkdir \"$(PROTO_DIR)\validate\""
	cmd /C "if not exist \"$(PROTO_DIR)\google\api\" mkdir \"$(PROTO_DIR)\google\api\""
	cmd /C "if not exist \"$(PROTO_DIR)\protoc-gen-openapiv2\options\" mkdir \"$(PROTO_DIR)\protoc-gen-openapiv2\options\""
	cmd /C "if not exist \"$(API_DIR)\"              mkdir \"$(API_DIR)\""
	cmd /C "if not exist \"$(SWAGGER_DIR)\"          mkdir \"$(SWAGGER_DIR)\""
else
	mkdir -p "$(PROTO_DIR)/validate" "$(PROTO_DIR)/google/api" "$(PROTO_DIR)/protoc-gen-openapiv2/options" "$(API_DIR)" "$(SWAGGER_DIR)/swagger-ui"
endif

download-protos: dirs
	curl -sSL https://raw.githubusercontent.com/envoyproxy/protoc-gen-validate/main/validate/validate.proto -o $(PROTO_DIR)/validate/validate.proto
	curl -sSL https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/annotations.proto -o $(PROTO_DIR)/google/api/annotations.proto
	curl -sSL https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/http.proto -o $(PROTO_DIR)/google/api/http.proto
	curl -sSL https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/descriptor.proto -o $(PROTO_DIR)/google/api/descriptor.proto
	curl -sSL https://raw.githubusercontent.com/grpc-ecosystem/grpc-gateway/main/protoc-gen-openapiv2/options/annotations.proto -o $(PROTO_DIR)/protoc-gen-openapiv2/options/annotations.proto
	curl -sSL https://raw.githubusercontent.com/grpc-ecosystem/grpc-gateway/main/protoc-gen-openapiv2/options/openapiv2.proto -o $(PROTO_DIR)/protoc-gen-openapiv2/options/openapiv2.proto

download-swagger-ui: dirs
ifeq ($(IS_CMD),cmd.exe)
	powershell -Command "(New-Object Net.WebClient).DownloadFile('https://github.com/swagger-api/swagger-ui/archive/refs/tags/v5.20.0.zip','swagger-ui.zip')"
	powershell -Command "Expand-Archive -Path swagger-ui.zip -DestinationPath . -Force"
	xcopy /E /I /Y swagger-ui-5.20.0\dist\* \"$(SWAGGER_DIR)\swagger-ui\" >nul
	del swagger-ui.zip & rmdir /S /Q swagger-ui-5.20.0
	( \
		echo window.onload = function^() {; \
		echo   window.ui = SwaggerUIBundle({^; \
		echo     url: \"/swagger.json\",^; \
		echo     dom_id: '#swagger-ui',^; \
		echo     deepLinking: true,^; \
		echo     presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],^; \
		echo     plugins: [SwaggerUIBundle.plugins.DownloadUrl],^; \
		echo     layout: \"StandaloneLayout\"^; \
		echo   });^; \
		echo }; \
	) > "$(SWAGGER_DIR)\swagger-ui\swagger-initializer.js"
else
	curl -sSL https://github.com/swagger-api/swagger-ui/archive/refs/tags/v5.20.0.tar.gz \
	  | tar -xz --strip-components=2 -C $(SWAGGER_DIR)/swagger-ui swagger-ui-5.20.0/dist
	printf '%s\n' \
	'window.onload = function() {' \
	'  window.ui = SwaggerUIBundle({' \
	'    url: "/swagger.json",' \
	'    dom_id: "#swagger-ui",' \
	'    deepLinking: true,' \
	'    presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],' \
	'    plugins: [SwaggerUIBundle.plugins.DownloadUrl],' \
	'    layout: "StandaloneLayout"' \
	'  });' \
	'};' > $(SWAGGER_DIR)/swagger-ui/swagger-initializer.js
endif

proto-gen: proto-deps download-protos download-swagger-ui
	protoc -I $(PROTO_DIR) \
		--go_out=$(API_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(API_DIR) --go-grpc_opt=paths=source_relative \
		--validate_out=lang=go:$(API_DIR) --validate_opt=paths=source_relative \
		--grpc-gateway_out=$(API_DIR) --grpc-gateway_opt=paths=source_relative \
		--openapiv2_out=$(SWAGGER_DIR) --openapiv2_opt=logtostderr=true,allow_merge=true \
		$(PROTO_DIR)/orders.proto
	go mod tidy

proto: proto-gen

clean:
ifeq ($(IS_CMD),cmd.exe)
	cmd /C "if exist \"$(API_DIR)\"   rmdir /s /q \"$(API_DIR)\""
	cmd /C "if exist \"$(SWAGGER_DIR)\" rmdir /s /q \"$(SWAGGER_DIR)\""
	cmd /C "if exist \"$(PROTO_DIR)\\validate\"   rmdir /s /q \"$(PROTO_DIR)\\validate\""
	cmd /C "if exist \"$(PROTO_DIR)\\google\"     rmdir /s /q \"$(PROTO_DIR)\\google\""
	cmd /C "if exist \"$(PROTO_DIR)\\protoc-gen-openapiv2\" rmdir /s /q \"$(PROTO_DIR)\\protoc-gen-openapiv2\""
else
	rm -rf "$(API_DIR)" "$(SWAGGER_DIR)" "$(PROTO_DIR)/validate" "$(PROTO_DIR)/google" "$(PROTO_DIR)/protoc-gen-openapiv2"
endif


migrate-up:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir $(MIGRATIONS_DIR) postgres "$$DB_DSN" up

migrate-down:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir $(MIGRATIONS_DIR) postgres "$$DB_DSN" down

test:
	go test ./...

coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out