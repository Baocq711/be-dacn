SHELL := powershell.exe
.SHELLFLAGS := -NoProfile -Command

PROTO_DIR := protos
OUT_DIR := pb

.PHONY: gen clean

proto:
	@if (-not (Test-Path "$(OUT_DIR)")) { New-Item -ItemType Directory -Force -Path "$(OUT_DIR)" | Out-Null }; $$protosDir = (Resolve-Path "$(PROTO_DIR)").Path; $$protoFiles = Get-ChildItem -Path "$(PROTO_DIR)" -Filter "*.proto" -Recurse | ForEach-Object { $$_.FullName.Substring($$protosDir.Length + 1).Replace('\', '/') }; if ($$protoFiles) { protoc --proto_path="$(PROTO_DIR)" --go_out="$(OUT_DIR)" --go_opt=paths=source_relative --go-grpc_out="$(OUT_DIR)" --go-grpc_opt=paths=source_relative $$protoFiles; Write-Host "✅ Sinh code thanh cong vao thu muc $(OUT_DIR)/!" -ForegroundColor Green; } else { Write-Host "❌ Khong tim thay file .proto nao!" -ForegroundColor Red; }

clean:
	@if (Test-Path "$(OUT_DIR)") { Remove-Item -Recurse -Force "$(OUT_DIR)" }; Write-Host "✅ Da don dep thu muc $(OUT_DIR)/" -ForegroundColor Yellow

gen:
	go generate ./...