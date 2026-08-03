# Default: list available recipes
default:
    @just --list

# 개발 모드 (hot reload)
dev:
    wails dev

# 현재 OS용 빌드 (macOS면 .app)
build:
    wails build -clean

# macOS 빌드 (Apple Silicon)
build-mac:
    wails build -clean -platform darwin/arm64

# macOS 빌드 (Intel)
build-mac-intel:
    wails build -clean -platform darwin/amd64

# macOS 빌드 (universal — Intel + Apple Silicon 합본)
build-mac-universal:
    wails build -clean -platform darwin/universal

# Windows 빌드 (x64) — macOS에서 크로스컴파일 시 docker 필요
# Docker Desktop이 실행 중이어야 함
build-windows:
    wails build -clean -platform windows/amd64 -nsis

# Windows ARM 빌드 (Surface Pro X 등)
build-windows-arm:
    wails build -clean -platform windows/arm64

# Windows 빌드 (NSIS 설치 프로그램까지 함께 — .exe + 인스톨러)
build-windows-installer:
    wails build -clean -platform windows/amd64 -nsis

# Wails TypeScript 바인딩 재생성 (Go 모델/메서드 바꿨을 때)
gen:
    wails generate module

# Typst 템플릿 두 사본 동기화 (typst/ → internal/typst/templates/)
# typst/ 에서 손으로 편집한 뒤 빌드 전에 한 번씩 실행
sync-templates:
    cp typst/table.typ typst/balls.typ typst/diagram.typ internal/typst/templates/

# 템플릿만으로 Typst 단독 컴파일 (Wails 없이 빠른 시각 확인용)
# typst/data.json 의 공 위치를 손으로 바꿔 보면서 디자인 튜닝할 때
preview-typst:
    cd typst && typst compile diagram.typ _preview.png --format=png --ppi=120
    @echo "→ typst/_preview.png"

# 모든 산출물 삭제
clean:
    rm -rf build/bin frontend/dist frontend/node_modules
    rm -f typst/_preview.png

# 의존성 점검 (Go modules + npm)
deps:
    go mod tidy
    cd frontend && npm install

# 빌드 결과물 위치 안내
where:
    @echo "macOS:   build/bin/billiards-diagram.app"
    @echo "Windows: build/bin/billiards-diagram.exe"
