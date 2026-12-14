# culturelecture-scrape

<p>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=Go&logoColor=white" />
  <a href="https://github.com/DarkKaiser/culturelecture-scrape/blob/master/LICENSE">
    <img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-yellow.svg" target="_blank" />
  </a>
</p>

대형마트 문화센터의 강좌 정보를 자동으로 수집·필터링하고, 템플릿 기반의 엑셀(`.xlsx`) 파일로 저장하는 CLI 도구입니다.

---

## 주요 기능

- **다중 문화센터 병렬 수집**: 이마트(GraphQL API)와 롯데마트 문화센터 강좌를 고루틴 기반으로 병렬 수집하며, 수집 전 점포·강좌군 정합성 및 템플릿 파일 존재 여부를 사전 검증(Fast-Fail)합니다.
- **모집 학기 자동 감지**: `search_year`, `search_season`을 비워두면 롯데마트 강좌 페이지에서 현재 모집 중인 모든 학기를 실시간으로 자동 감지해 수집합니다. (학기 전환기 복수 학기 동시 수집 지원, 필요 시 YAML에서 특정 학기 수동 지정 가능)
- **다단계 강좌 필터링 및 사유별 집계**: 수강생 생년월일 기준으로 나이(세)와 만 개월 수를 자동 계산해 수강 불가 강좌를 걸러내고, 필터링 완료 시 사유별 제외 건수를 로그로 집계합니다.
- **포맷 통일 및 템플릿 기반 엑셀 출력**: 마트별 점포명·수강료(`N,NNN원`)·강좌횟수(`N회`) 표기를 통일하고, `culturelecture-scrape.template.xlsx` 템플릿을 기반으로 개강일순 정렬·날짜/시간 서식·상세페이지 하이퍼링크·자동 필터가 적용된 엑셀 문서를 바로 생성합니다.

---

## 수집 대상 지점

| 마트 | 수집 지점 | 상태 |
| :--- | :--- | :---: |
| **이마트** | 여수점, 순천점 | 활성 |
| **롯데마트** | 여수점 | 활성 |
| **홈플러스** | 광양점, 순천점 | 비활성 *(2026.09.30 문화센터 사업 종료)* |

---

## 필터링 규칙

수집된 강좌는 아래 4단계 파이프라인을 순서대로 거치며, 조건에 해당하는 강좌는 출력에서 제외됩니다.

| 순서 | 규칙명 | 제외 조건 |
| :-: | :--- | :--- |
| 1 | **접수마감** | 접수 상태가 `접수마감`인 강좌 |
| 2 | **평일주간** | 평일(월~금) `16:00` 이전 시작 강좌 *(단, `holidays`에 등록된 공휴일 날짜는 예외로 포함)* |
| 3 | **제외키워드** | 강좌명에 사전 정의된 관심 외 키워드(발레, 밸리댄스 등)가 포함된 강좌 |
| 4 | **연령제한** | 강좌명의 연령·개월 수·초등 학년·출생연도 표기가 수강생 생년월일 기준 범위를 벗어나는 강좌 |

---

## 설치 및 빌드

### 요구 사항
- **Go 1.26** 이상

### 소스 다운로드 및 빌드
```bash
git clone https://github.com/DarkKaiser/culturelecture-scrape.git
cd culturelecture-scrape
go mod download

# 실행 파일 빌드 (Windows: culturelecture-scrape.exe)
go build ./cmd/culturelecture-scrape
```

---

## 설정 방법 (`culturelecture-scrape.yaml`)

프로젝트 루트(또는 실행 파일과 같은 디렉터리)의 `culturelecture-scrape.yaml` 파일을 환경에 맞게 설정합니다.

```yaml
# 1. 공통 검색 조건 (비워두면 현재 모집 중인 모든 학기 자동 감지)
search_year: ""
search_season: ""

# 2. 수강생 생년월일 (필수 - 유효한 달력 날짜 검증 수행)
student:
  birth_year: 2016
  birth_month: 3
  birth_day: 18

# 3. 평일 주간 필터 예외 공휴일 (YYYY-MM-DD)
holidays:
  - "2026-05-05"

# 4. 프로바이더별 특수 설정
providers:
  emart:
    api_key: "<이마트_AppSync_x-api-key>"
```

| 설정 키 | 필수 여부 | 설명 |
| :--- | :---: | :--- |
| `search_year`, `search_season` | 선택 | 둘 다 비워두면 **자동 감지 모드**로 동작합니다. 특정 학기만 조회할 때는 두 값을 모두 입력합니다. (`search_season`: `"봄"`, `"여름"`, `"가을"`, `"겨울"`, 롯데마트 조회에 적용되며 이마트는 항상 현재 모집 중인 강좌를 수집) |
| `student.birth_year` / `birth_month` / `birth_day` | 필수 | 수강생 생년월일. 연령(`세`) 및 만 개월 수 계산과 달력 날짜 유효성 검증에 사용됩니다. |
| `holidays` | 선택 | 평일이라도 주말처럼 수강 가능한 공휴일/휴무일 목록 (`YYYY-MM-DD` 형식). |
| `providers.emart.api_key` | 필수 | 이마트 문화센터 GraphQL API(`AWS AppSync`) 인증용 `x-api-key` 토큰. |

> **이마트 `api_key` 추출 방법**
> 1. 브라우저에서 [이마트 문화센터 수강신청 페이지](https://www.cultureclub.emart.com/enrolment)에 접속합니다.
> 2. `F12`로 개발자 도구를 열고 **네트워크(Network)** 탭에서 `graphql` POST 요청을 선택합니다.
> 3. **요청 헤더(Request Headers)**의 `x-api-key` 값을 복사해 `providers.emart.api_key`에 입력합니다.

---

## 사용 방법

### 기본 실행
```bash
# 소스에서 바로 실행
go run ./cmd/culturelecture-scrape

# 빌드된 바이너리 실행 (Windows PowerShell)
.\culturelecture-scrape.exe
```

### CLI 플래그

| 플래그 | 기본값 | 설명 |
| :--- | :--- | :--- |
| `-config` | `culturelecture-scrape.yaml` | YAML 설정 파일 경로 |
| `-template` | `culturelecture-scrape.template.xlsx` | 엑셀 출력 기반 템플릿 파일 경로 |

```bash
go run ./cmd/culturelecture-scrape -config /path/to/custom-config.yaml -template /path/to/custom-template.xlsx
```

> **참고**: 기본 실행 시 현재 디렉터리에 `culturelecture-scrape.template.xlsx` 파일이 반드시 존재해야 합니다. 템플릿 파일은 원본을 수정하지 않고 새 결과 파일을 생성하므로 삭제하지 마세요.

---

## 출력 결과물

실행이 완료되면 현재 디렉터리에 타임스탬프가 포함된 엑셀 문서가 생성됩니다.

| 파일명 | 시트명 | 설명 |
| :--- | :--- | :--- |
| `culturelecture-scrape-YYYYMMDDhhmmss.xlsx` | `문화센터 수집 강좌` *(템플릿 시트명 유지)* | 통합 수집·필터링·정렬된 최종 강좌 목록 |

### 엑셀 컬럼 구성 (`A` ~ `M`열)
- **기본 데이터 (`A`~`L`열)**: `점포`, `강좌그룹`, `강좌명`, `강사명`, `개강일`, `시작시간`, `종료시간`, `요일`, `수강료`, `강좌횟수`, `접수상태`, `상세페이지`
- **사용자 작업 열 (`M`열)**: `최근에 수집된 강좌와 비교` *(공란, 서식 자동 적용)*
- **자동 적용 서식 및 기능**:
  - **정렬**: 개강일(`E`열) → 시작시간(`F`열) → 점포명(`A`열) 오름차순 자동 정렬
  - **날짜/시간 타입**: `E`열(`yyyy-mm-dd`), `F·G`열(`hh:mm`)을 엑셀 날짜/시간 시리얼로 기록
  - **하이퍼링크**: `L`열 상세페이지 URL에 클릭 가능한 외부 링크 자동 연결
  - **템플릿 보존**: 1행 헤더 서식·열 너비·1행 틀 고정·85% 배율 유지 및 자동 필터 범위(`A1:M<마지막행>`) 자동 갱신

---

## 프로젝트 구조

```text
culturelecture-scrape/
├── cmd/culturelecture-scrape/      # CLI 진입점, 플래그 파싱 및 실행 오케스트레이션
├── internal/
│   ├── config/                     # YAML 설정 로드 및 유효성 검증
│   ├── domain/                     # Lecture, Student 등 핵심 도메인 모델
│   ├── exporter/                   # Exporter 인터페이스 및 Excel(.xlsx) / CSV 구현체
│   ├── filter/                     # 4종 강좌 필터링 규칙 및 사유별 집계 파이프라인
│   └── scraper/
│       ├── fetcher.go              # 공통 HTTP 클라이언트 (커넥션 풀, 타임아웃, UA)
│       ├── scraper.go              # 병렬 검증·수집 오케스트레이터
│       └── provider/               # 마트별 수집기 (emart, lottemart, homeplus)
├── culturelecture-scrape.yaml          # 통합 설정 파일
└── culturelecture-scrape.template.xlsx # 엑셀 출력용 템플릿 파일
```

---

## 테스트 실행

```bash
go test -cover ./...
```

---

## 🤝 Contributing

Contributions, issues and feature requests are welcome.<br />
Feel free to check [issues page](https://github.com/DarkKaiser/culturelecture-scrape/issues) if you want to contribute.

## Author

👤 **DarkKaiser**

- Blog: [@DarkKaiser](http://www.darkkaiser.com)
- Github: [@DarkKaiser](https://github.com/DarkKaiser)
