SHELL := /bin/zsh

PROTO_DIR := protos
OUT_DIR := pb

# Để Make tự lấy và parse danh sách file thành dạng cách nhau bởi khoảng trắng (space)
PROTO_FILES := $(shell cd $(PROTO_DIR) 2>/dev/null && find . -type f -name "*.proto" 2>/dev/null)

.PHONY: gen clean proto

proto:
	@mkdir -p $(OUT_DIR)
	@if [ -z "$(PROTO_FILES)" ]; then \
		printf "\033[31m❌ Khong tim thay file .proto nao!\033[0m\n"; \
	else \
		cd $(PROTO_DIR) && protoc --proto_path=. \
			--go_out=$(CURDIR)/$(OUT_DIR) --go_opt=paths=source_relative \
			--go-grpc_out=$(CURDIR)/$(OUT_DIR) --go-grpc_opt=paths=source_relative \
			$(PROTO_FILES); \
		printf "\033[32m✅ Sinh code thanh cong vao thu muc $(OUT_DIR)/!\033[0m\n"; \
	fi
	
clean:
	@if (Test-Path "$(OUT_DIR)") { Remove-Item -Recurse -Force "$(OUT_DIR)" }; Write-Host "✅ Da don dep thu muc $(OUT_DIR)/" -ForegroundColor Yellow

gen:
	go generate ./...
