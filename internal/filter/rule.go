package filter

import "github.com/darkkaiser/culturelecture-scrape/internal/domain"

// Rule 각 수집기로부터 가져온 강좌 데이터 중에서, 불필요한 강좌를 걸러내기 위한
// '단일 필터링 조건'을 정의하는 인터페이스입니다.
type Rule interface {
	// Name 필터링 사유별 집계 및 로깅 시 이 규칙을 식별할 수 있는 한글 명칭을 반환합니다.
	Name() string

	// IsExcluded 강좌가 이 규칙에 의해 제외되어야 하면 true를 반환합니다.
	IsExcluded(lecture *domain.Lecture) bool
}
