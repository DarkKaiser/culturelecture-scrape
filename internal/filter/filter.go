package filter

import (
	"fmt"
	"log"
	"strings"

	"github.com/darkkaiser/culturelecture-scrape/internal/domain"
)

// Filter 수집된 전체 강좌 목록을 순회하며, 사전에 정의된 여러 필터링 규칙(Rule)을 차례대로 적용합니다.
// 조건에 부합하여 제외되어야 할 강좌는 ScrapeExcluded 플래그가 true 로 설정됩니다.
func Filter(lectures []domain.Lecture, studentMonths, studentAge int, holidays []string) {
	// 1. 필터링 파이프라인 구성
	rules := []Rule{
		NewClosedReceptionRule(),                   // 접수 마감된 강좌 제외
		NewWeekdayDaytimeRule(holidays),            // 평일 주간 강좌 제외 (공휴일은 제외하지 않음)
		NewTitleExcludeKeywordRule(),               // 원치 않는 키워드가 포함된 강좌 제외
		NewAgeLimitRule(studentMonths, studentAge), // 대상 연령이 맞지 않는 강좌 제외
	}

	log.Println("수집된 강좌 데이터에 대한 필터링 작업을 시작합니다.")

	// 2. 강좌별 규칙 적용 및 사유별 제외 건수 집계
	preExcludedCount := 0
	ruleExcludedCounts := make([]int, len(rules))

	for i := range lectures {
		// 이전 단계(다른 처리기)에서 이미 제외 처리된 강좌라면, 추가 필터링 없이 건너뜁니다.
		if lectures[i].ScrapeExcluded {
			preExcludedCount++
			continue
		}

		// 등록된 규칙들을 순차적으로 적용합니다.
		for ruleIdx, rule := range rules {
			if rule.IsExcluded(&lectures[i]) {
				// 단 하나의 규칙이라도 '제외 대상'이라고 판단하면, 즉시 플래그를 설정하고 해당 규칙 건수를 집계한 뒤 다음 강좌로 넘어갑니다.
				lectures[i].ScrapeExcluded = true
				ruleExcludedCounts[ruleIdx]++
				break
			}
		}
	}

	// 3. 필터링 결과 및 사유별 통계 집계 로깅
	excludedCount := preExcludedCount
	for _, c := range ruleExcludedCounts {
		excludedCount += c
	}

	log.Printf("필터링 작업이 모두 완료되었습니다. (전체 강좌: %d건, 남은 강좌: %d건, 제외된 강좌: %d건)", len(lectures), len(lectures)-excludedCount, excludedCount)

	if excludedCount > 0 {
		breakdown := make([]string, 0, len(rules)+1)
		if preExcludedCount > 0 {
			breakdown = append(breakdown, fmt.Sprintf("사전제외 %d건", preExcludedCount))
		}
		for ruleIdx, rule := range rules {
			breakdown = append(breakdown, fmt.Sprintf("%s %d건", rule.Name(), ruleExcludedCounts[ruleIdx]))
		}
		log.Printf("▶ 필터링 제외 사유별 집계: %s", strings.Join(breakdown, ", "))
	}
}
