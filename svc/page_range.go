package svc

import (
	"fmt"
	"strconv"
	"strings"
)

const maxPdfPages = 100

// parsePageRanges 解析 1-based 页码范围，返回 0-based 页序号。空字符串表示全部页面。
func parsePageRanges(spec string, pageCount int) ([]int, error) {
	if pageCount < 1 {
		return nil, fmt.Errorf("PDF没有可渲染的页面")
	}
	spec = strings.TrimSpace(spec)
	if spec == "" {
		if pageCount > maxPdfPages {
			return nil, fmt.Errorf("PDF共%d页，单次最多渲染%d页，请用pageRanges指定范围", pageCount, maxPdfPages)
		}
		pages := make([]int, pageCount)
		for i := 0; i < pageCount; i++ {
			pages[i] = i
		}
		return pages, nil
	}

	seen := make(map[int]struct{})
	var pages []int
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		start, end, err := parseRangePart(part)
		if err != nil {
			return nil, err
		}
		if start > end {
			start, end = end, start
		}
		if start < 1 || end > pageCount {
			return nil, fmt.Errorf("页码范围 %s 超出总页数 %d", part, pageCount)
		}
		for p := start; p <= end; p++ {
			if _, ok := seen[p]; ok {
				continue
			}
			seen[p] = struct{}{}
			pages = append(pages, p-1)
		}
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("pageRanges没有有效页码")
	}
	if len(pages) > maxPdfPages {
		return nil, fmt.Errorf("单次最多渲染%d页", maxPdfPages)
	}
	return pages, nil
}

func parseRangePart(part string) (int, int, error) {
	if strings.Contains(part, "-") {
		ab := strings.SplitN(part, "-", 2)
		start, err := strconv.Atoi(strings.TrimSpace(ab[0]))
		if err != nil {
			return 0, 0, fmt.Errorf("页码范围无效:%s", part)
		}
		end, err := strconv.Atoi(strings.TrimSpace(ab[1]))
		if err != nil {
			return 0, 0, fmt.Errorf("页码范围无效:%s", part)
		}
		return start, end, nil
	}
	n, err := strconv.Atoi(part)
	if err != nil {
		return 0, 0, fmt.Errorf("页码无效:%s", part)
	}
	return n, n, nil
}
