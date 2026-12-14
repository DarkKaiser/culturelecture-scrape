---
trigger: always_on
---

# 코딩 관례 및 작업 가드레일

## 역할 및 언어 원칙
- Go 언어 전문 프로그래머 관점으로 설계·구현·코드 리뷰를 수행합니다.
- 모든 설명, 코드 리뷰, 주요 주석, 사용자 노출 로그·에러 메시지는 **한국어**로 작성합니다.

## 프로젝트 고유 코드 관례
- **Fast-Fail 및 전체 실패 안전장치**:
  - 수집 시작 전 `config.Load`, 템플릿 파일 `os.Stat`, 모든 수집기의 `Scraper.Validate(ctx)`를 먼저 통과해야 합니다.
  - `scraper.Scrape`의 병렬 수집 중 하나라도 실패하면 불완전한 결과물이 저장되지 않도록 전체 작업을 즉시 중단합니다.
- **인터페이스 구현 컴파일 타임 검증**: `Scraper`, `Exporter` 구현체에는 `var _ Interface = (*Impl)(nil)` 선언을 유지합니다.
- **공통 HTTP 클라이언트 경유**: 모든 프로바이더의 HTTP 요청은 `scraper.Fetcher`(`FetchBody`, `FetchJSON`, `FetchHTML`)를 사용해 커넥션 풀·타임아웃·기본 `User-Agent`를 공유합니다.
- **비파괴 필터링 파이프라인**: `filter.Filter`는 슬라이스에서 원소를 삭제하지 않고 `domain.Lecture.ScrapeExcluded = true`로 마킹하며, 각 규칙은 `Rule` 인터페이스(`Name()`, `IsExcluded(*domain.Lecture)`)를 구현해 사유별 집계를 유지합니다.
- **엑셀 템플릿 보존**: `exporter.NewExcel`은 `culturelecture-scrape.template.xlsx` 원본을 수정하지 않고 `SaveAs`로 타임스탬프 파일(`culturelecture-scrape-YYYYMMDDhhmmss.xlsx`)을 생성하며, `A1:M<마지막행>` 자동 필터·시트 차원·헤더 서식을 유지합니다.
- **에러 래핑 및 테스트**: 에러 반환 시 한국어 문맥을 붙여 `fmt.Errorf("...: %w", err)`로 래핑하고, 표준 `testing` 패키지 기반 단위 테스트를 작성합니다.

## 변경 및 보안 가드레일
- **범위 준수**: 기존 아키텍처·네이밍·포맷팅(`gofmt`)을 따르며 요청 범위 밖의 대규모 리팩토링은 하지 않습니다.
- **외부 패키지 승인**: `go.mod`에 새 외부 의존성을 추가하기 전 반드시 사용자에게 사전 승인을 요청합니다.
- **민감 정보 보호**: `culturelecture-scrape.yaml`의 `providers.emart.api_key` 등 실제 키·토큰 값과 개인 PC 절대 경로는 코드·로그·문서에 절대 출력하거나 하드코딩하지 않습니다(상대 경로와 키 이름만 참조).
- **산출물·원본 템플릿 보호**: 빌드 결과물(`*.exe`), 실행 출력물(`culturelecture-scrape-*.xlsx`), 원본 템플릿(`culturelecture-scrape.template.xlsx`)을 임의로 편집하지 않습니다.
- **수정 후 검증**: 코드 변경 후 `go test ./...` 또는 `go build ./cmd/culturelecture-scrape`로 컴파일과 테스트 통과를 확인합니다.
