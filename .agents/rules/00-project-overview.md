---
trigger: always_on
---

# 프로젝트 개요 (`culturelecture-scrape`)

## 목적 및 실행 형태
- 대형마트(이마트·롯데마트) 문화센터 강좌를 병렬 수집·필터링해 템플릿 기반 엑셀(`.xlsx`)로 저장하는 **로컬 Go CLI 도구**입니다.
- 상시 구동 서버 프로그램이 아니며, 사용자가 소스에서 직접 실행하거나 빌드된 바이너리를 실행합니다.

## 기술 스택 및 주요 의존성 (`go.mod`)
- **Go**: `1.26.0`
- **HTML 파싱**: `github.com/PuerkitoBio/goquery v1.11.0`
- **엑셀 출력**: `github.com/xuri/excelize/v2 v2.11.1`
- **동시성 제어**: `golang.org/x/sync v0.24.0` (`errgroup`)
- **설정 파싱**: `gopkg.in/yaml.v3 v3.0.1`
- **문자열 유틸**: `github.com/darkkaiser/notify-server v1.2.0` (`pkg/strutil`)

## 핵심 디렉토리 및 파일 역할
- `cmd/culturelecture-scrape/`: CLI 진입점(`-config`, `-template` 플래그 파싱 및 6단계 실행 오케스트레이션)
- `internal/config/`: YAML 설정 로드 및 유효성 검증(`search_year`/`search_season` 쌍 검증, 생년월일 검증)
- `internal/domain/`: 핵심 도메인 모델(`Lecture`, `ReceptionStatus`, `Student`)
- `internal/scraper/`: 공통 `Scraper` 인터페이스, `errgroup` 병렬 검증·수집 오케스트레이터(`scraper.go`), 공유 HTTP 클라이언트(`fetcher.go`)
- `internal/scraper/provider/`: 마트별 수집기 구현체
  - `emart.go`: 활성 (AWS AppSync GraphQL API, `providers.emart.api_key` 필요)
  - `lottemart.go`: 활성 (HTML 파싱, `search_year`/`search_season` 미입력 시 모집 학기 자동 감지)
  - `homeplus.go`: 비활성 (`main.go`에서 주석 처리 — 2026.09.30 문화센터 사업 종료)
- `internal/filter/`: 4단계 강좌 필터 파이프라인(`접수마감` → `평일주간` → `제외키워드` → `연령제한`) 및 사유별 집계
- `internal/exporter/`: `Exporter` 인터페이스 및 구현체(기본 출력은 템플릿 기반 `excel.go`, `csv.go` 병존)
- `culturelecture-scrape.yaml`: 로컬 실행 설정 파일 (`providers.emart.api_key` 민감 키 포함)
- `culturelecture-scrape.template.xlsx`: 엑셀 출력 원본 템플릿 파일 (1행 헤더·열 너비·틀 고정·배율 유지용)

## 로컬 실행·빌드·테스트 명령어
- **빌드**: `go build ./cmd/culturelecture-scrape`
- **소스 실행**: `go run ./cmd/culturelecture-scrape` (옵션: `-config <yaml>`, `-template <xlsx>`)
- **테스트 및 커버리지**: `go test -cover ./...`
