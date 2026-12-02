package filter

import (
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/darkkaiser/culturelecture-scrape/internal/domain"
)

// WeekdayDaytimeRule 평일(월~금) 중 낮 시간대(16시 이전)에 개설된 강좌를 필터링 대상으로 표시하는 규칙입니다.
// 직장인이나 오후 이후에만 수강이 가능한 사용자를 위해, 참여가 사실상 어려운 평일 낮 강좌를 결과에서 제외합니다.
// 단, 공휴일로 등록된 날짜의 강좌는 직장인도 참여 가능하므로 이 규칙의 제외 대상에서 조건부 제외합니다.
type WeekdayDaytimeRule struct {
	weekdays []string // 평일 요일 목록 (월요일 ~ 금요일). 여기에 해당하는 요일의 강좌만 시간 조건을 추가로 검사합니다.
	holidays []string // 필터에서 제외할 공휴일 날짜 목록 (YYYY-MM-DD 형식). 공휴일은 평일이더라도 강좌를 제외하지 않습니다.
}

// 컴파일 타임에 인터페이스 구현 여부를 검증합니다.
var _ Rule = (*WeekdayDaytimeRule)(nil)

// NewWeekdayDaytimeRule WeekdayDaytimeRule의 인스턴스를 생성합니다.
func NewWeekdayDaytimeRule(holidays []string) *WeekdayDaytimeRule {
	return &WeekdayDaytimeRule{
		weekdays: []string{"월요일", "화요일", "수요일", "목요일", "금요일"},
		holidays: holidays,
	}
}

// Name 필터링 사유별 집계 로그에 표시할 규칙 명칭을 반환합니다.
func (r *WeekdayDaytimeRule) Name() string {
	return "평일주간"
}

// IsExcluded 다음 세 조건을 모두 만족하는 강좌에 대해 true를 반환합니다.
//  1. 강좌 요일이 평일(월~금)에 해당하고
//  2. 강좌 개강일이 공휴일 목록에 포함되지 않으며
//  3. 강좌 시작 시각이 16시 미만(오전~오후 4시 이전)인 경우
//
// 시작 시간("hh:mm" 또는 "h:mm" 형식) 파싱에 실패한 강좌는 데이터 품질 오류로 판단하여 제외하지 않고 오류를 로그로 남깁니다.
func (r *WeekdayDaytimeRule) IsExcluded(lecture *domain.Lecture) bool {
	if slices.Contains(r.weekdays, lecture.Weekday) && !slices.Contains(r.holidays, lecture.StartDate) {
		hour, err := parseStartHour(lecture.StartTime)
		if err != nil {
			log.Printf("데이터 형식 오류: 강좌 시작 시각을 분석할 수 없습니다. (강좌명: %s, 입력된 시각: %s, 상세 원인: %v)", lecture.Title, lecture.StartTime, err)
			return false
		}

		if hour < 16 {
			return true
		}
	}

	return false
}

// parseStartHour "HH:MM" 또는 한 자리 시("H:MM") 형식의 시각 문자열에서 시(0~23)를 안전하게 추출합니다.
func parseStartHour(raw string) (int, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, fmt.Errorf("시작 시각이 비어 있습니다")
	}

	hourStr, minStr, ok := strings.Cut(trimmed, ":")
	if !ok || strings.Contains(minStr, ":") {
		return 0, fmt.Errorf("유효한 HH:MM 형식이 아닙니다")
	}

	hour, err := strconv.Atoi(hourStr)
	if err != nil || hour < 0 || hour > 23 {
		return 0, fmt.Errorf("시(hour) 값이 0~23 범위의 정수가 아닙니다")
	}

	minute, err := strconv.Atoi(minStr)
	if err != nil || minute < 0 || minute > 59 {
		return 0, fmt.Errorf("분(minute) 값이 0~59 범위의 정수가 아닙니다")
	}

	return hour, nil
}
