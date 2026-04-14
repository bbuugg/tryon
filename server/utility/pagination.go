package utility

import "github.com/gogf/gf/v2/text/gstr"

func ResolvePagination(page, perPage, defaultPerPage, maxPerPage int) (int, int, int) {
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = defaultPerPage
	}
	if maxPerPage > 0 && perPage > maxPerPage {
		perPage = maxPerPage
	}
	offset := (page - 1) * perPage
	return page, perPage, offset
}

func ParseCommaList(value string) []string {
	if value == "" {
		return nil
	}
	return gstr.SplitAndTrim(value, ",")
}
