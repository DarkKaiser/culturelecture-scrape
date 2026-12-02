package domain

import (
	"fmt"
	"time"
)

// Student 수강생(아이)의 기본 정보를 담는 구조체입니다.
type Student struct {
	BirthYear  int `yaml:"birth_year"`  // 태어난 년도 (예: 2016)
	BirthMonth int `yaml:"birth_month"` // 태어난 월 (1~12)
	BirthDay   int `yaml:"birth_day"`   // 태어난 일 (1~31)
}

// Validate 수강생 생년월일이 유효한 범위와 실제 달력 날짜인지 검증합니다.
func (s *Student) Validate() error {
	if s.BirthYear < 1900 || s.BirthYear > 2100 {
		return fmt.Errorf("수강생 출생연도(student.birth_year)가 유효하지 않습니다 (입력값: %d)", s.BirthYear)
	}
	if s.BirthMonth < 1 || s.BirthMonth > 12 {
		return fmt.Errorf("수강생 출생월(student.birth_month)은 1~12 사이여야 합니다 (입력값: %d)", s.BirthMonth)
	}
	if s.BirthDay < 1 || s.BirthDay > 31 {
		return fmt.Errorf("수강생 출생일(student.birth_day)은 1~31 사이여야 합니다 (입력값: %d)", s.BirthDay)
	}

	// time.Date는 존재하지 않는 날짜(예: 평년 2월 29일, 4월 31일)를 다음 달로 정규화하므로,
	// 변환 후 연·월·일이 입력값과 모두 일치하는지 대조해 실제 달력 날짜 여부를 검증합니다.
	d := time.Date(s.BirthYear, time.Month(s.BirthMonth), s.BirthDay, 0, 0, 0, 0, time.UTC)
	if d.Year() != s.BirthYear || int(d.Month()) != s.BirthMonth || d.Day() != s.BirthDay {
		return fmt.Errorf("수강생 생년월일이 유효한 달력 날짜가 아닙니다 (%04d-%02d-%02d)", s.BirthYear, s.BirthMonth, s.BirthDay)
	}

	return nil
}

// CalculateAge 수강생의 한국식 나이를 계산합니다.
func (s *Student) CalculateAge(now time.Time) int {
	return now.Year() - s.BirthYear + 1
}

// CalculateMonths 수강생의 생년월일을 기준으로 현재 만 개월 수를 O(1)로 계산합니다.
// 반복적인 AddDate(0, 1, 0) 호출 시 발생하는 월말 날짜 누적 드리프트(예: 1월 31일 → 3월 3일 → 4월 3일)를
// 방지하기 위해 연·월 차이와 일(Day) 비교로 직접 산출합니다.
func (s *Student) CalculateMonths(now time.Time) int {
	months := (now.Year()-s.BirthYear)*12 + int(now.Month()) - s.BirthMonth
	if now.Day() < s.BirthDay {
		months--
	}
	if months < 0 {
		return 0
	}

	return months
}
