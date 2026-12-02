package exporter

import (
	"archive/zip"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/darkkaiser/culturelecture-scrape/internal/domain"
)

// createTestTemplate 테스트용 임시 엑셀 템플릿 파일을 생성합니다.
// 실제 템플릿과 동일하게 '문화센터 수집 강좌' 시트, A1:M1 헤더, 그리고 2~10행에 잔여 스타일/빈 행을 포함합니다.
func createTestTemplate(t *testing.T, path string) {
	t.Helper()

	f := excelize.NewFile()
	defer f.Close()

	const sheetName = "문화센터 수집 강좌"
	defaultSheet := f.GetSheetName(0)
	if err := f.SetSheetName(defaultSheet, sheetName); err != nil {
		t.Fatalf("테스트 템플릿 시트명 변경 실패: %v", err)
	}

	headers := []string{"점포", "강좌그룹", "강좌명", "강사명", "개강일", "시작시간", "종료시간", "요일", "수강료", "강좌횟수", "접수상태", "상세페이지", "최근에 수집된 강좌와 비교"}
	for i, h := range headers {
		col, err := excelize.ColumnNumberToName(i + 1)
		if err != nil {
			t.Fatalf("열 이름 변환 실패: %v", err)
		}
		if err := f.SetCellValue(sheetName, col+"1", h); err != nil {
			t.Fatalf("테스트 템플릿 헤더 기록 실패: %v", err)
		}
	}

	// 실제 템플릿에 남아 있던 잔여 빈 행(배경색 등) 상황을 재현합니다.
	yellowStyle, err := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Color: []string{"FFFF00"}, Pattern: 1},
	})
	if err != nil {
		t.Fatalf("테스트 템플릿 잔여 스타일 생성 실패: %v", err)
	}
	for row := 2; row <= 10; row++ {
		if err := f.SetCellStyle(sheetName, "A"+strconv.Itoa(row), "M"+strconv.Itoa(row), yellowStyle); err != nil {
			t.Fatalf("테스트 템플릿 잔여 행 스타일 지정 실패: %v", err)
		}
	}

	if err := f.SaveAs(path); err != nil {
		t.Fatalf("테스트 템플릿 파일 저장 실패: %v", err)
	}
}

func TestExcelExporter_Export(t *testing.T) {
	tempDir := t.TempDir()
	templatePath := filepath.Join(tempDir, "template.xlsx")
	createTestTemplate(t, templatePath)

	corruptedTemplate := filepath.Join(tempDir, "corrupted.xlsx")
	if err := os.WriteFile(corruptedTemplate, []byte("not-a-valid-xlsx-file"), 0644); err != nil {
		t.Fatalf("손상된 템플릿 생성 실패: %v", err)
	}

	dummyLectures := []domain.Lecture{
		{
			StoreName:      "이마트 순천",
			Category:       "어린이",
			Title:          "늦은 개강 강좌",
			Instructor:     "박강사",
			StartDate:      "2027-01-10",
			StartTime:      "14:00",
			EndTime:        "15:00",
			Weekday:        "일요일",
			Price:          "3000",
			SessionCount:   "1",
			Status:         domain.ReceptionStatusPossible,
			DetailPageURL:  "https://www.cultureclub.emart.com/class/1",
			ScrapeExcluded: false,
		},
		{
			StoreName:      "롯데마트 여수점",
			Category:       "성인",
			Title:          "필터링 제외 강좌",
			Instructor:     "이필터",
			StartDate:      "2026-12-01",
			StartTime:      "10:00",
			EndTime:        "11:00",
			Weekday:        "화요일",
			Price:          "10,000원",
			SessionCount:   "1회",
			Status:         domain.ReceptionStatusClosed,
			DetailPageURL:  "https://culture.lottemart.com/excluded",
			ScrapeExcluded: true,
		},
		{
			StoreName:      "롯데마트 여수점",
			Category:       "",
			Title:          "같은 날짜 늦은 시간 강좌",
			Instructor:     "김강사",
			StartDate:      "2026-12-05",
			StartTime:      "15:00",
			EndTime:        "15:40",
			Weekday:        "토요일",
			Price:          "50,000원",
			SessionCount:   "5회",
			Status:         domain.ReceptionStatusStandBy,
			DetailPageURL:  "https://culture.lottemart.com/class/2",
			ScrapeExcluded: false,
		},
		{
			StoreName:      "롯데마트 여수점",
			Category:       "키즈",
			Title:          "가장 빠른 개강 강좌",
			Instructor:     "최강사",
			StartDate:      "2026-12-05",
			StartTime:      "11:00",
			EndTime:        "11:40",
			Weekday:        "토요일",
			Price:          "5,000원",
			SessionCount:   "1회",
			Status:         domain.ReceptionStatusPossible,
			DetailPageURL:  "https://culture.lottemart.com/class/1",
			ScrapeExcluded: false,
		},
		{
			StoreName:      "이마트 여수",
			Category:       "특강",
			Title:          "개강일 미정 강좌",
			Instructor:     "",
			StartDate:      "",
			StartTime:      "미정",
			EndTime:        "",
			Weekday:        "토요일",
			Price:          "무료",
			SessionCount:   "1회",
			Status:         domain.ReceptionStatus(999), // 범위 초과 상태값 방어 테스트
			DetailPageURL:  "상세주소없음",
			ScrapeExcluded: false,
		},
	}

	tests := []struct {
		name         string
		templatePath string
		filename     string
		lectures     []domain.Lecture
		wantErr      bool
		errContains  string
		validate     func(t *testing.T, filePath string)
	}{
		{
			name:         "성공: 필터링·개강일정렬·날짜시간시리얼·하이퍼링크·잔여행정리 검증",
			templatePath: templatePath,
			filename:     filepath.Join(tempDir, "success_test.xlsx"),
			lectures:     dummyLectures,
			wantErr:      false,
			validate: func(t *testing.T, filePath string) {
				f, err := excelize.OpenFile(filePath)
				if err != nil {
					t.Fatalf("생성된 엑셀 파일을 열 수 없습니다: %v", err)
				}
				defer f.Close()

				// 1. 시트명 유지 검증
				sheet := f.GetSheetName(0)
				if sheet != "문화센터 수집 강좌" {
					t.Errorf("시트명 불일치: got=%q, want=%q", sheet, "문화센터 수집 강좌")
				}

				// 2. 전체 행 수 검증: 헤더 1행 + 필터링 통과 4건 = 총 5행 (잔여 빈 행 10행까지 정리되어야 함)
				rows, err := f.GetRows(sheet)
				if err != nil {
					t.Fatalf("시트 행 읽기 실패: %v", err)
				}
				if len(rows) != 5 {
					t.Fatalf("저장된 행 수 불일치: got=%d, want=5", len(rows))
				}

				// Dimension 확인: 기존 잔여 행(10행)이 제거되어 마지막 행이 5행이어야 함
				maxRow, err := getSheetMaxRow(f, sheet)
				if err != nil {
					t.Fatalf("시트 차원 조회 실패: %v", err)
				}
				if maxRow != 5 {
					t.Errorf("시트 최대 행 불일치 (잔여 빈 행 정리 미흡): got=%d, want=5", maxRow)
				}

				// 3. 헤더 유지 검증
				if rows[0][0] != "점포" || rows[0][12] != "최근에 수집된 강좌와 비교" {
					t.Errorf("1행 헤더가 보존되지 않았습니다: %v", rows[0])
				}

				// 4. 정렬 순서 검증: 2026-12-05 11:00 -> 2026-12-05 15:00 -> 2027-01-10 14:00 -> 빈 개강일
				wantTitles := []string{
					"가장 빠른 개강 강좌",
					"같은 날짜 늦은 시간 강좌",
					"늦은 개강 강좌",
					"개강일 미정 강좌",
				}
				for i, wantTitle := range wantTitles {
					gotTitle, _ := f.GetCellValue(sheet, "C"+strconv.Itoa(i+2))
					if gotTitle != wantTitle {
						t.Errorf("%d행 강좌명 정렬 순서 불일치: got=%q, want=%q", i+2, gotTitle, wantTitle)
					}
				}

				// 5. E열(개강일) 날짜 시리얼 및 표시 형식 검증
				e2Formatted, _ := f.GetCellValue(sheet, "E2")
				if e2Formatted != "2026-12-05" {
					t.Errorf("E2 표시 날짜 불일치: got=%q, want=%q", e2Formatted, "2026-12-05")
				}
				e2Raw, _ := f.GetCellValue(sheet, "E2", excelize.Options{RawCellValue: true})
				if e2Raw != "46361" {
					t.Errorf("E2 엑셀 날짜 시리얼 불일치: got=%q, want=%q", e2Raw, "46361")
				}

				// 6. F·G열(시작/종료시간) 시간 시리얼 및 표시 형식 검증
				f2Formatted, _ := f.GetCellValue(sheet, "F2")
				if f2Formatted != "11:00" {
					t.Errorf("F2 표시 시간 불일치: got=%q, want=%q", f2Formatted, "11:00")
				}
				f2RawStr, _ := f.GetCellValue(sheet, "F2", excelize.Options{RawCellValue: true})
				f2Raw, err := strconv.ParseFloat(f2RawStr, 64)
				if err != nil || math.Abs(f2Raw-(11.0/24.0)) > 1e-9 {
					t.Errorf("F2 엑셀 시간 시리얼 불일치: got=%q, want≈%f", f2RawStr, 11.0/24.0)
				}

				// 7. L열 하이퍼링크 적용 검증 (유효 URL은 링크 연결, 비-URL은 링크 미연결)
				hasLink, target, err := f.GetCellHyperLink(sheet, "L2")
				if err != nil {
					t.Fatalf("L2 하이퍼링크 조회 실패: %v", err)
				}
				if !hasLink || target != "https://culture.lottemart.com/class/1" {
					t.Errorf("L2 하이퍼링크 불일치: hasLink=%v, target=%q", hasLink, target)
				}

				hasLinkNonURL, _, err := f.GetCellHyperLink(sheet, "L5")
				if err != nil {
					t.Fatalf("L5 하이퍼링크 조회 실패: %v", err)
				}
				if hasLinkNonURL {
					t.Errorf("비-URL 값(L5)에는 하이퍼링크가 설정되면 안 됩니다")
				}

				// 8. 비정형 데이터 폴백 및 범위 초과 상태값("알수없음") 방어 검증
				f5Val, _ := f.GetCellValue(sheet, "F5")
				if f5Val != "미정" {
					t.Errorf("비정형 시간 폴백 불일치: got=%q, want=%q", f5Val, "미정")
				}
				k5Val, _ := f.GetCellValue(sheet, "K5")
				if k5Val != "알수없음" {
					t.Errorf("범위 초과 상태값 폴백 불일치: got=%q, want=%q", k5Val, "알수없음")
				}

				// 9. 행 높이 검증
				ht, err := f.GetRowHeight(sheet, 2)
				if err != nil {
					t.Fatalf("행 높이 조회 실패: %v", err)
				}
				if math.Abs(ht-excelDataRowHeight) > 0.01 {
					t.Errorf("데이터 행 높이 불일치: got=%v, want=%v", ht, excelDataRowHeight)
				}

				// 10. 원본 입력 슬라이스 순서가 변경되지 않았는지 확인
				if dummyLectures[0].Title != "늦은 개강 강좌" {
					t.Errorf("Export()가 원본 lectures 슬라이스를 변경했습니다")
				}
			},
		},
		{
			name:         "성공: 강좌 데이터가 0건일 때 헤더만 유지 및 잔여 빈 행 정리",
			templatePath: templatePath,
			filename:     filepath.Join(tempDir, "empty_test.xlsx"),
			lectures:     []domain.Lecture{},
			wantErr:      false,
			validate: func(t *testing.T, filePath string) {
				f, err := excelize.OpenFile(filePath)
				if err != nil {
					t.Fatalf("엑셀 파일 열기 실패: %v", err)
				}
				defer f.Close()

				sheet := f.GetSheetName(0)
				rows, err := f.GetRows(sheet)
				if err != nil {
					t.Fatalf("행 읽기 실패: %v", err)
				}
				if len(rows) != 1 {
					t.Errorf("빈 강좌 저장 시 헤더 1행만 남아야 합니다. got=%d", len(rows))
				}
				maxRow, err := getSheetMaxRow(f, sheet)
				if err != nil {
					t.Fatalf("차원 조회 실패: %v", err)
				}
				if maxRow != 1 {
					t.Errorf("빈 강좌 저장 시 잔여 빈 행이 제거되어 최대 행은 1이어야 합니다. got=%d", maxRow)
				}
			},
		},
		{
			name:         "성공: 모든 강좌가 필터링 제외되었을 때 헤더만 유지",
			templatePath: templatePath,
			filename:     filepath.Join(tempDir, "all_filtered_test.xlsx"),
			lectures:     []domain.Lecture{dummyLectures[1]},
			wantErr:      false,
			validate: func(t *testing.T, filePath string) {
				f, err := excelize.OpenFile(filePath)
				if err != nil {
					t.Fatalf("엑셀 파일 열기 실패: %v", err)
				}
				defer f.Close()

				sheet := f.GetSheetName(0)
				rows, err := f.GetRows(sheet)
				if err != nil {
					t.Fatalf("행 읽기 실패: %v", err)
				}
				if len(rows) != 1 {
					t.Errorf("모든 강좌가 제외되었으므로 헤더 1행만 남아야 합니다. got=%d", len(rows))
				}
			},
		},
		{
			name:         "실패: 존재하지 않는 템플릿 파일 경로",
			templatePath: filepath.Join(tempDir, "not_exist_template.xlsx"),
			filename:     filepath.Join(tempDir, "out.xlsx"),
			lectures:     dummyLectures,
			wantErr:      true,
			errContains:  "템플릿 로드 오류",
		},
		{
			name:         "실패: 손상된 템플릿 파일",
			templatePath: corruptedTemplate,
			filename:     filepath.Join(tempDir, "out.xlsx"),
			lectures:     dummyLectures,
			wantErr:      true,
			errContains:  "템플릿 로드 오류",
		},
		{
			name:         "실패: 존재하지 않는 상위 디렉터리에 저장 시도",
			templatePath: templatePath,
			filename:     filepath.Join(tempDir, "not_exist_dir", "out.xlsx"),
			lectures:     dummyLectures,
			wantErr:      true,
			errContains:  "파일 저장 오류",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exp := NewExcel(tt.templatePath, tt.filename)
			err := exp.Export(tt.lectures)

			if (err != nil) != tt.wantErr {
				t.Fatalf("Export() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
				t.Errorf("Export() 에러 메시지 불일치\ngot:  %q\nwant contains: %q", err.Error(), tt.errContains)
			}
			if !tt.wantErr && tt.validate != nil {
				tt.validate(t, tt.filename)
			}
		})
	}
}

func TestExcelExporter_WithProjectTemplate(t *testing.T) {
	projectTemplate := filepath.Join("..", "..", "culturelecture-scrape.template.xlsx")
	if _, err := os.Stat(projectTemplate); os.IsNotExist(err) {
		t.Skipf("프로젝트 템플릿 파일(%s)이 없어 통합 호환성 테스트를 건너뜁니다.", projectTemplate)
	}

	outPath := filepath.Join(t.TempDir(), "project_template_output.xlsx")
	lectures := []domain.Lecture{
		{
			StoreName:     "이마트 여수",
			Category:      "",
			Title:         "테스트 특강 2",
			Instructor:    "강사B",
			StartDate:     "2027-01-09",
			StartTime:     "14:00",
			EndTime:       "15:00",
			Weekday:       "토요일",
			Price:         "5000",
			SessionCount:  "1",
			Status:        domain.ReceptionStatusPossible,
			DetailPageURL: "https://www.cultureclub.emart.com/class/test2",
		},
		{
			StoreName:     "롯데마트 여수점",
			Category:      "",
			Title:         "테스트 특강 1",
			Instructor:    "강사A",
			StartDate:     "2026-12-05",
			StartTime:     "11:00",
			EndTime:       "11:40",
			Weekday:       "토요일",
			Price:         "5,000원",
			SessionCount:  "1회",
			Status:        domain.ReceptionStatusPossible,
			DetailPageURL: "https://culture.lottemart.com/test1",
		},
	}

	exp := NewExcel(projectTemplate, outPath)
	if err := exp.Export(lectures); err != nil {
		t.Fatalf("실제 템플릿 기반 Export() 실패: %v", err)
	}

	f, err := excelize.OpenFile(outPath)
	if err != nil {
		t.Fatalf("출력 엑셀 파일 열기 실패: %v", err)
	}
	defer f.Close()

	sheet := f.GetSheetName(0)
	if sheet != "문화센터 수집 강좌" {
		t.Errorf("시트명 불일치: got=%q, want=%q", sheet, "문화센터 수집 강좌")
	}

	// 기존 템플릿의 283행까지 있던 잔여 빈 행이 제거되어 정확히 3행(헤더 1 + 데이터 2)이어야 함
	maxRow, err := getSheetMaxRow(f, sheet)
	if err != nil {
		t.Fatalf("시트 차원 조회 실패: %v", err)
	}
	if maxRow != 3 {
		t.Errorf("실제 템플릿 출력 최대 행 불일치: got=%d, want=3", maxRow)
	}
	actualRows, err := countSheetRows(f, sheet)
	if err != nil {
		t.Fatalf("실제 행 수 조회 실패: %v", err)
	}
	if actualRows != 3 {
		t.Errorf("실제 XML 행 수 불일치 (잔여 빈 행 미제거): got=%d, want=3", actualRows)
	}

	// 열 너비 보존 확인 (C열: 강좌명 130.07 근처)
	cWidth, err := f.GetColWidth(sheet, "C")
	if err != nil {
		t.Fatalf("C열 너비 조회 실패: %v", err)
	}
	if cWidth < 100 {
		t.Errorf("템플릿의 C열 너비가 보존되지 않았습니다: got=%v", cWidth)
	}

	// 1행 틀 고정 보존 확인
	panes, err := f.GetPanes(sheet)
	if err != nil {
		t.Fatalf("틀 고정 정보 조회 실패: %v", err)
	}
	if !panes.Freeze || panes.YSplit != 1 {
		t.Errorf("1행 틀 고정이 보존되지 않았습니다: %+v", panes)
	}

	// 저장된 .xlsx 내부 XML 구조 정밀 검증 (자동 필터 범위, 시트 차원, 하이퍼링크 태그, 85% 배율 보존)
	sheetXML := readZipEntryText(t, outPath, "xl/worksheets/sheet1.xml")
	for _, wantSnippet := range []string{
		`dimension ref="A1:M3"`,
		`autoFilter ref="$A$1:$M$3"`,
		`zoomScale="85"`,
		`state="frozen"`,
		`<hyperlink ref="L2"`,
		`<hyperlink ref="L3"`,
	} {
		if !strings.Contains(sheetXML, wantSnippet) {
			t.Errorf("출력 sheet1.xml에 기대하는 요소(%s)가 누락되었습니다", wantSnippet)
		}
	}
	// 기존 템플릿의 283행 잔여 데이터가 완전히 사라졌는지 확인
	if strings.Contains(sheetXML, `r="4"`) {
		t.Errorf("출력 sheet1.xml에 4행 이후 잔여 행 데이터가 남아 있습니다")
	}
}

func readZipEntryText(t *testing.T, zipPath, entryName string) string {
	t.Helper()
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("zip 파일 열기 실패: %v", err)
	}
	defer zr.Close()

	for _, f := range zr.File {
		if f.Name == entryName {
			rc, err := f.Open()
			if err != nil {
				t.Fatalf("zip 엔트리(%s) 열기 실패: %v", entryName, err)
			}
			defer rc.Close()
			b, err := io.ReadAll(rc)
			if err != nil {
				t.Fatalf("zip 엔트리(%s) 읽기 실패: %v", entryName, err)
			}
			return string(b)
		}
	}
	t.Fatalf("zip 파일(%s)에서 엔트리(%s)를 찾을 수 없습니다", zipPath, entryName)
	return ""
}
