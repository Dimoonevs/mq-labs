PROTO_DIR=proto
OUT_DIR=shared/pb

proto:
	docker run --rm -v "$$(pwd):/workspace" -w /workspace \
		ghcr.io/bufbuild/buf:1.45.0 generate

up:
	docker compose up --build

down:
	docker compose down -v