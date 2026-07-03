.PHONY: run build clean mod frontend frontend-dev

# 一键构建：前端 + 后端 → 单二进制文件
build: frontend
	@mkdir -p internal/frontend/dist
	@rm -rf internal/frontend/dist/*
	@cp -r frontend/dist/* internal/frontend/dist/
	@echo "前端 dist 已复制到 internal/frontend/dist/"
	go build -o bin/lite-baas ./cmd/server/
	@echo "构建完成: bin/lite-baas (含前端)"

# 仅构建前端
frontend:
	cd frontend && npm run build

# 启动服务（开发模式，前端由 Vite 独立提供）
run: mod
	go run ./cmd/server/

# 生产模式：前端嵌入在二进制内，直接启动
serve: build
	./bin/lite-baas

# 安装 Go 依赖
mod:
	go mod tidy
	go mod download

# 清理
clean:
	rm -rf bin/ data/ internal/frontend/dist

# 前端开发服务器
frontend-dev:
	cd frontend && npm run dev
