package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/darkkaiser/culturelecture-scrape/internal/domain"
)

// Config YAML 설정 파일에서 읽어 온 프로그램 전체 설정을 담는 구조체입니다.
type Config struct {
	// 수집 대상 연도 (예: "2026"). search_season과 함께 비워두면 현재 모집 중인 학기를 자동 감지합니다.
	SearchYear string `yaml:"search_year"`

	// 수집 대상 시즌 (봄/여름/가을/겨울). search_year와 함께 비워두면 현재 모집 중인 학기를 자동 감지합니다.
	SearchSeason string `yaml:"search_season"`

	// 수강생(아이) 기본 정보입니다.
	Student domain.Student `yaml:"student"`

	// 공휴일 목록 (YYYY-MM-DD 형식). 평일 주간 강좌 제외 규칙에서 예외적으로 수집을 허용(포함)할 날짜들입니다.
	Holidays []string `yaml:"holidays"`

	// Provider별 추가 설정을 담는 중첩 맵입니다.
	Providers map[string]map[string]string `yaml:"providers"`
}

// Load 지정된 경로의 YAML 설정 파일을 읽어 Config 구조체로 파싱한 뒤 반환합니다.
func Load(path string) (*Config, error) {
	// 설정 파일 전체를 메모리로 읽어 들입니다.
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("설정 로드 오류: 지정된 경로(%s)에서 파일을 읽을 수 없습니다. (파일 부재 또는 권한 부족) - %w", path, err)
	}

	// YAML 바이트 슬라이스를 Config 구조체로 역직렬화합니다.
	cfg := &Config{}
	err = yaml.Unmarshal(data, cfg)
	if err != nil {
		return nil, fmt.Errorf("설정 파싱 오류: YAML 형식이 올바르지 않습니다. (구문 오류 또는 타입 불일치) - %w", err)
	}

	// 검색연도와 검색시즌은 둘 다 입력(수동 지정)하거나 둘 다 비워야(자동 감지) 합니다.
	// 둘 중 하나만 입력된 불완전한 조합은 즉시 에러를 반환하여 오작동을 방지합니다.
	hasYear := strings.TrimSpace(cfg.SearchYear) != ""
	hasSeason := strings.TrimSpace(cfg.SearchSeason) != ""
	if hasYear != hasSeason {
		return nil, fmt.Errorf("설정 초기화 오류: 검색연도(search_year)와 검색시즌(search_season)은 둘 다 입력하거나, 자동 감지를 위해 둘 다 비워야 합니다")
	}

	// 수강생 생년월일이 누락되었거나 존재하지 않는 날짜(예: 2월 30일)이면 연령 필터링이 오작동하므로 즉시 차단합니다.
	if err := cfg.Student.Validate(); err != nil {
		return nil, fmt.Errorf("설정 초기화 오류: %w", err)
	}

	return cfg, nil
}
