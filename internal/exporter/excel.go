package exporter

import (
	"cmp"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/darkkaiser/culturelecture-scrape/internal/domain"
)

const (
	// excelDataStartRow 템플릿의 1행(헤더) 다음 행부터 강좌 데이터를 기록합니다.
	excelDataStartRow = 2

	// excelDataRowHeight 템플릿의 데이터 행 기본 높이(pt)입니다.
	excelDataRowHeight = 17.6

	// excelFontFamily 템플릿과 동일한 기본 글꼴입니다.
	excelFontFamily = "맑은 고딕"

	// excelFontSize 템플릿 데이터 영역의 기본 글꼴 크기(pt)입니다.
	excelFontSize = 10

	// excelHyperlinkColor 상세페이지 하이퍼링크 글자 색상(표준 엑셀 링크 파란색)입니다.
	excelHyperlinkColor = "0563C1"

	// excelLastColumn 템플릿의 마지막 컬럼(M열: 최근에 수집된 강좌와 비교)입니다.
	excelLastColumn = "M"
)

// excelRowStyles 데이터 행의 각 열에 적용할 엑셀 스타일 ID 모음입니다.
type excelRowStyles struct {
	centerText int
	leftText   int
	rightText  int
	date       int
	time       int
	hyperlink  int
}

// excelExporter Exporter 인터페이스의 엑셀(.xlsx) 템플릿 기반 구현체입니다.
type excelExporter struct {
	templatePath string // 기반이 될 템플릿 엑셀 파일 경로
	filename     string // 저장할 출력 엑셀 파일 경로 및 이름
}

// 컴파일 타임에 인터페이스 구현 여부를 검증합니다.
var _ Exporter = (*excelExporter)(nil)

// NewExcel 지정된 템플릿 엑셀 파일을 기반으로 강좌 데이터를 저장하는 Exporter를 생성합니다.
func NewExcel(templatePath, filename string) Exporter {
	return &excelExporter{
		templatePath: templatePath,
		filename:     filename,
	}
}

// Export 수집된 강좌 목록을 템플릿 엑셀 파일에 채워 새 엑셀 파일로 저장합니다.
func (e *excelExporter) Export(lectures []domain.Lecture) error {
	log.Println("수집된 강좌 데이터를 엑셀 포맷으로 내보내는 작업을 시작합니다.")

	// 템플릿 엑셀 파일을 엽니다. (원본 템플릿은 수정하지 않고 SaveAs로 새 파일 저장)
	f, err := excelize.OpenFile(e.templatePath)
	if err != nil {
		return fmt.Errorf("템플릿 로드 오류: 지정된 경로(%s)의 엑셀 템플릿 파일을 열 수 없습니다. 상세 오류: %w", e.templatePath, err)
	}
	defer f.Close()

	// 템플릿의 첫 번째 시트 이름을 그대로 유지하여 데이터를 기록합니다.
	sheet := f.GetSheetName(0)
	if sheet == "" {
		return fmt.Errorf("템플릿 구조 오류: 엑셀 템플릿 파일(%s)에 유효한 시트가 존재하지 않습니다", e.templatePath)
	}

	// 템플릿의 2행 이하에 남아 있는 기존 빈 행 및 잔여 서식을 정리합니다.
	// 1행(헤더)과 열 너비, 틀 고정, 화면 배율 설정은 그대로 유지됩니다.
	if err := clearExistingDataRows(f, sheet); err != nil {
		return fmt.Errorf("템플릿 초기화 오류: 기존 데이터 영역을 정리하는 데 실패하였습니다. 상세 오류: %w", err)
	}

	// 데이터 행에 적용할 템플릿 기준 스타일 세트를 생성합니다.
	styles, err := createExcelRowStyles(f)
	if err != nil {
		return fmt.Errorf("스타일 초기화 오류: 엑셀 데이터 행 스타일을 생성하는 데 실패하였습니다. 상세 오류: %w", err)
	}

	// 필터링에서 제외된 강좌를 걸러내고, 개강일 → 시작시간 → 점포명 오름차순으로 안정 정렬합니다.
	filtered := filterAndSortLectures(lectures)

	// 2행부터 필터링·정렬된 강좌 데이터를 한 행씩 기록합니다.
	for i, lecture := range filtered {
		rowIdx := excelDataStartRow + i
		if err := writeLectureRow(f, sheet, rowIdx, lecture, styles); err != nil {
			return fmt.Errorf("파일 쓰기 오류: %d행에 강좌 데이터를 기록하는 데 실패하였습니다. 상세 오류: %w", rowIdx, err)
		}
	}

	// 자동 필터 및 시트 차원(Dimension) 범위를 실제 데이터 마지막 행(데이터 0건이면 헤더 행인 A1:M1)으로 갱신합니다.
	lastRow := len(filtered) + 1
	dataRange := fmt.Sprintf("A1:%s%d", excelLastColumn, lastRow)
	if err := f.AutoFilter(sheet, dataRange, nil); err != nil {
		return fmt.Errorf("필터 설정 오류: 자동 필터 범위(%s)를 갱신하는 데 실패하였습니다. 상세 오류: %w", dataRange, err)
	}
	if err := f.SetSheetDimension(sheet, dataRange); err != nil {
		return fmt.Errorf("시트 차원 설정 오류: 시트 범위(%s)를 갱신하는 데 실패하였습니다. 상세 오류: %w", dataRange, err)
	}

	// 새 파일명으로 엑셀 문서를 저장합니다.
	if err := f.SaveAs(e.filename); err != nil {
		return fmt.Errorf("파일 저장 오류: 지정된 경로(%s)에 엑셀 파일을 저장할 수 없습니다. 상세 오류: %w", e.filename, err)
	}

	log.Printf("총 %d건의 강좌 데이터를 엑셀 파일(%s)에 성공적으로 저장하였습니다.", len(filtered), e.filename)

	return nil
}

// clearExistingDataRows 시트의 2행 이하에 존재하는 기존 데이터 및 잔여 스타일 행을 모두 제거합니다.
func clearExistingDataRows(f *excelize.File, sheet string) error {
	dimMaxRow, err := getSheetMaxRow(f, sheet)
	if err != nil {
		return err
	}

	streamRows, err := countSheetRows(f, sheet)
	if err != nil {
		return err
	}

	maxRow := max(dimMaxRow, streamRows)

	// 아래 행부터 역순으로 제거하면 뒤쪽 행 인덱스 이동 비용 없이 깔끔하게 정리됩니다.
	for row := maxRow; row >= excelDataStartRow; row-- {
		if err := f.RemoveRow(sheet, row); err != nil {
			return fmt.Errorf("%d행 제거 실패: %w", row, err)
		}
	}

	return nil
}

// countSheetRows 시트 XML에 실제로 존재하는 전체 행(빈 스타일 행 포함)의 개수를 반환합니다.
func countSheetRows(f *excelize.File, sheet string) (int, error) {
	rows, err := f.Rows(sheet)
	if err != nil {
		return 0, fmt.Errorf("시트 행 스트림 조회 실패: %w", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		count++
	}
	if err := rows.Error(); err != nil {
		return 0, fmt.Errorf("시트 행 스트림 순회 실패: %w", err)
	}
	return count, nil
}

// getSheetMaxRow 시트의 Dimension 메타데이터를 바탕으로 마지막 행 번호를 반환합니다.
func getSheetMaxRow(f *excelize.File, sheet string) (int, error) {
	dim, err := f.GetSheetDimension(sheet)
	if err != nil {
		return 0, fmt.Errorf("시트 차원 조회 실패: %w", err)
	}
	if dim == "" {
		return 0, nil
	}

	// "A1:M283" 형태이면 끝 셀("M283")에서 행 번호를 추출하고, 단일 셀("A1")이면 그대로 파싱합니다.
	parts := strings.Split(dim, ":")
	endCell := parts[len(parts)-1]
	_, maxRow, err := excelize.CellNameToCoordinates(endCell)
	if err != nil {
		return 0, fmt.Errorf("시트 차원(%s) 좌표 파싱 실패: %w", dim, err)
	}

	return maxRow, nil
}

// createExcelRowStyles 템플릿의 열별 정렬 및 표시 형식에 맞는 데이터 행 스타일을 생성합니다.
func createExcelRowStyles(f *excelize.File) (excelRowStyles, error) {
	baseFont := func() *excelize.Font {
		return &excelize.Font{
			Family: excelFontFamily,
			Size:   excelFontSize,
		}
	}

	centerText, err := f.NewStyle(&excelize.Style{
		Font:      baseFont(),
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return excelRowStyles{}, err
	}

	leftText, err := f.NewStyle(&excelize.Style{
		Font:      baseFont(),
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	if err != nil {
		return excelRowStyles{}, err
	}

	rightText, err := f.NewStyle(&excelize.Style{
		Font:      baseFont(),
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	if err != nil {
		return excelRowStyles{}, err
	}

	dateFmt := "yyyy-mm-dd"
	dateStyle, err := f.NewStyle(&excelize.Style{
		Font:         baseFont(),
		Alignment:    &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		CustomNumFmt: &dateFmt,
	})
	if err != nil {
		return excelRowStyles{}, err
	}

	timeFmt := "hh:mm"
	timeStyle, err := f.NewStyle(&excelize.Style{
		Font:         baseFont(),
		Alignment:    &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		CustomNumFmt: &timeFmt,
	})
	if err != nil {
		return excelRowStyles{}, err
	}

	hyperlinkStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Family:    excelFontFamily,
			Size:      excelFontSize,
			Color:     excelHyperlinkColor,
			Underline: "single",
		},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	if err != nil {
		return excelRowStyles{}, err
	}

	return excelRowStyles{
		centerText: centerText,
		leftText:   leftText,
		rightText:  rightText,
		date:       dateStyle,
		time:       timeStyle,
		hyperlink:  hyperlinkStyle,
	}, nil
}

// filterAndSortLectures 제외 표시되지 않은 강좌만 추린 뒤, 개강일 → 시작시간 → 점포명 순으로 안정 정렬합니다.
// 원본 슬라이스를 변경하지 않도록 새 슬라이스를 반환합니다.
func filterAndSortLectures(lectures []domain.Lecture) []domain.Lecture {
	filtered := make([]domain.Lecture, 0, len(lectures))
	for _, lecture := range lectures {
		if lecture.ScrapeExcluded {
			continue
		}
		filtered = append(filtered, lecture)
	}

	slices.SortStableFunc(filtered, func(a, b domain.Lecture) int {
		if c := compareNonEmptyLast(a.StartDate, b.StartDate); c != 0 {
			return c
		}
		if c := compareNonEmptyLast(a.StartTime, b.StartTime); c != 0 {
			return c
		}
		return cmp.Compare(a.StoreName, b.StoreName)
	})

	return filtered
}

// compareNonEmptyLast 두 문자열을 오름차순으로 비교하되, 빈 문자열은 항상 뒤쪽에 배치합니다.
func compareNonEmptyLast(a, b string) int {
	aTrim := strings.TrimSpace(a)
	bTrim := strings.TrimSpace(b)
	switch {
	case aTrim == "" && bTrim == "":
		return 0
	case aTrim == "":
		return 1
	case bTrim == "":
		return -1
	default:
		return cmp.Compare(aTrim, bTrim)
	}
}

// writeLectureRow 지정된 행 번호에 단일 강좌의 값, 날짜/시간 시리얼, 하이퍼링크 및 셀 스타일을 기록합니다.
func writeLectureRow(f *excelize.File, sheet string, rowIdx int, lecture domain.Lecture, styles excelRowStyles) error {
	if err := f.SetRowHeight(sheet, rowIdx, excelDataRowHeight); err != nil {
		return err
	}

	// 날짜(E열)와 시간(F·G열)은 엑셀에서 날짜/시간 정렬 및 필터가 정상 동작하도록 시리얼 타입으로 변환합니다.
	// 형식이 비어 있거나 파싱할 수 없는 경우에는 원본 문자열을 그대로 기록합니다.
	var startDateVal any = lecture.StartDate
	if parsedDate, ok := parseExcelDate(lecture.StartDate); ok {
		startDateVal = parsedDate
	}

	var startTimeVal any = lecture.StartTime
	if parsedTime, ok := parseExcelTime(lecture.StartTime); ok {
		startTimeVal = parsedTime
	}

	var endTimeVal any = lecture.EndTime
	if parsedTime, ok := parseExcelTime(lecture.EndTime); ok {
		endTimeVal = parsedTime
	}

	url := strings.TrimSpace(lecture.DetailPageURL)
	detailStyle := styles.leftText
	if isHTTPURL(url) {
		detailStyle = styles.hyperlink
	}

	type cellSpec struct {
		col   string
		value any
		style int
	}

	cells := []cellSpec{
		{col: "A", value: lecture.StoreName, style: styles.centerText},
		{col: "B", value: lecture.Category, style: styles.centerText},
		{col: "C", value: lecture.Title, style: styles.leftText},
		{col: "D", value: lecture.Instructor, style: styles.centerText},
		{col: "E", value: startDateVal, style: styles.date},
		{col: "F", value: startTimeVal, style: styles.time},
		{col: "G", value: endTimeVal, style: styles.time},
		{col: "H", value: lecture.Weekday, style: styles.centerText},
		{col: "I", value: lecture.Price, style: styles.rightText},
		{col: "J", value: lecture.SessionCount, style: styles.centerText},
		{col: "K", value: receptionStatusString(lecture.Status), style: styles.centerText},
		{col: "L", value: url, style: detailStyle},
		// M열("최근에 수집된 강좌와 비교")은 사용자 수동 작업용 열이므로 값은 비워두고 서식만 맞춥니다.
		{col: "M", value: nil, style: styles.centerText},
	}

	for _, c := range cells {
		cellRef := fmt.Sprintf("%s%d", c.col, rowIdx)
		if c.value != nil {
			if err := f.SetCellValue(sheet, cellRef, c.value); err != nil {
				return err
			}
		}
		if err := f.SetCellStyle(sheet, cellRef, cellRef, c.style); err != nil {
			return err
		}
	}

	// 상세페이지(L열)가 유효한 HTTP/HTTPS URL이면 클릭 가능한 외부 하이퍼링크를 연결합니다.
	if isHTTPURL(url) {
		linkCell := fmt.Sprintf("L%d", rowIdx)
		if err := f.SetCellHyperLink(sheet, linkCell, url, "External"); err != nil {
			return err
		}
	}

	return nil
}

// parseExcelDate "YYYY-MM-DD" 형식 문자열을 UTC 기준 time.Time으로 변환합니다.
func parseExcelDate(s string) (time.Time, bool) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}

// parseExcelTime "HH:MM" 형식 문자열을 엑셀 시간 시리얼(하루 24시간 중 경과 비율, 0.0~1.0 미만)로 변환합니다.
func parseExcelTime(s string) (float64, bool) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return 0, false
	}
	t, err := time.Parse("15:04", trimmed)
	if err != nil {
		return 0, false
	}
	return float64(t.Hour()*60+t.Minute()) / (24.0 * 60.0), true
}

// isHTTPURL 문자열이 http:// 또는 https://로 시작하는 외부 웹 링크인지 판별합니다.
func isHTTPURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// receptionStatusString 접수 상태 열거형 값을 한글 문자열로 안전하게 변환합니다.
func receptionStatusString(status domain.ReceptionStatus) string {
	if int(status) >= 0 && int(status) < len(domain.ReceptionStatusStrings) {
		return domain.ReceptionStatusStrings[status]
	}
	return domain.ReceptionStatusStrings[domain.ReceptionStatusUnknown]
}
