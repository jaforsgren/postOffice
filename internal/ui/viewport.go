package ui

func calculateVisibleWindow(cursor int, totalItems int, visibleLines int) (startIdx int, endIdx int) {
	startIdx = 0
	endIdx = totalItems

	if totalItems > visibleLines {
		if cursor > visibleLines/2 {
			startIdx = cursor - visibleLines/2
			if startIdx+visibleLines > totalItems {
				startIdx = totalItems - visibleLines
			}
		}
		endIdx = startIdx + visibleLines
		if endIdx > totalItems {
			endIdx = totalItems
		}
	}

	return startIdx, endIdx
}
