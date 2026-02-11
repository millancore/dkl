package render

import (
	"fmt"
	"strings"

	"github.com/millancore/dkl/internal/container"
)

var detailColumns = []string{"id", "name", "image", "state", "status", "ports", "command", "networks"}

func Detail(containers []container.Container, selected []string) {
	if len(selected) == 0 {
		selected = detailColumns
	}

	cols := resolveColumns(selected)
	if len(cols) == 0 {
		fmt.Println("no valid columns selected")
		return
	}

	// Find max label width for alignment
	labelWidth := 0
	for _, col := range cols {
		if len(col.header) > labelWidth {
			labelWidth = len(col.header)
		}
	}

	for i, c := range containers {
		if i > 0 {
			fmt.Println()
		}

		for _, col := range cols {
			val := col.get(c)
			label := fmt.Sprintf("%s%-*s%s", colorBold, labelWidth, col.header, colorReset)

			if col.color != nil {
				val = col.color(val) + colorReset
			}

			// Multi-value fields: show each on its own line
			if col.key == "ports" && strings.Contains(val, ", ") {
				fmt.Printf("  %s %s %s\n", label, colorGray+":"+colorReset, splitFirst(val, ", "))
				for _, extra := range splitRest(val, ", ") {
					fmt.Printf("  %*s   %s\n", labelWidth, "", extra)
				}
				continue
			}

			fmt.Printf("  %s %s %s\n", label, colorGray+":"+colorReset, val)
		}

		// Separator between containers
		if i < len(containers)-1 {
			fmt.Println(colorGray + "  " + strings.Repeat("─", 50) + colorReset)
		}
	}
}

func splitFirst(s, sep string) string {
	parts := strings.Split(s, sep)
	if len(parts) > 0 {
		return parts[0]
	}
	return s
}

func splitRest(s, sep string) []string {
	parts := strings.Split(s, sep)
	if len(parts) > 1 {
		return parts[1:]
	}
	return nil
}
