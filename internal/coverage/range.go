package coverage

import "sort"

type LineRange struct {
	Start int
	End   int
}

func MergeRanges(ranges []LineRange) []LineRange {
	if len(ranges) == 0 {
		return nil
	}

	sorted := make([]LineRange, len(ranges))
	copy(sorted, ranges)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Start < sorted[j].Start
	})

	merged := []LineRange{sorted[0]}
	for _, r := range sorted[1:] {
		last := &merged[len(merged)-1]
		if r.Start <= last.End+1 {
			if r.End > last.End {
				last.End = r.End
			}
		} else {
			merged = append(merged, r)
		}
	}
	return merged
}

func Coverage(ranges []LineRange, totalLines int) float64 {
	if totalLines == 0 || len(ranges) == 0 {
		return 0.0
	}
	merged := MergeRanges(ranges)
	covered := 0
	for _, r := range merged {
		covered += r.End - r.Start + 1
	}
	if covered > totalLines {
		covered = totalLines
	}
	return float64(covered) / float64(totalLines)
}
