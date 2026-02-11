package render

import (
	"fmt"
	"os"
	"strings"

	"github.com/millancore/dkl/internal/container"
	"golang.org/x/term"
)

const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
	colorCyan   = "\033[36m"
	colorGray   = "\033[90m"
	colorBold   = "\033[1m"
)

func Table(containers []container.Container, selected []string) {
	cols := resolveColumns(selected)
	if len(cols) == 0 {
		fmt.Fprintln(os.Stderr, "no valid columns selected")
		return
	}

	// Calculate column widths from data
	for i := range cols {
		cols[i].width = len(cols[i].header)
	}
	for _, c := range containers {
		for i := range cols {
			val := cols[i].get(c)
			if len(val) > cols[i].width {
				cols[i].width = len(val)
			}
		}
	}

	// Cap columns to terminal width
	termWidth := getTermWidth()
	capColumnsToFit(cols, termWidth)

	// Print header
	printHeader(cols)

	// Print rows
	for _, c := range containers {
		printRow(cols, c)
	}
}

func printHeader(cols []column) {
	var parts []string
	for _, col := range cols {
		parts = append(parts, fmt.Sprintf("%s%-*s%s", colorBold, col.width, col.header, colorReset))
	}
	fmt.Println(strings.Join(parts, colorGray+" | "+colorReset))

	var sep []string
	for _, col := range cols {
		sep = append(sep, strings.Repeat("─", col.width))
	}
	fmt.Println(colorGray + strings.Join(sep, "─┼─") + colorReset)
}

func printRow(cols []column, c container.Container) {
	var parts []string
	for _, col := range cols {
		val := truncate(col.get(c), col.width)
		padded := fmt.Sprintf("%-*s", col.width, val)
		if col.color != nil {
			padded = col.color(val) + fmt.Sprintf("%-*s", col.width-len(val), "") + colorReset
		}
		parts = append(parts, padded)
	}
	fmt.Println(strings.Join(parts, colorGray+" | "+colorReset))
}

func stateColor(state string) string {
	switch strings.ToLower(state) {
	case "running":
		return colorGreen + state
	case "exited", "dead":
		return colorRed + state
	case "paused", "restarting", "created":
		return colorYellow + state
	default:
		return state
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

func getTermWidth() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		return 120
	}
	return w
}

func capColumnsToFit(cols []column, termWidth int) {
	separatorWidth := (len(cols) - 1) * 3 // " | "
	totalContent := 0
	for _, c := range cols {
		totalContent += c.width
	}

	total := totalContent + separatorWidth
	if total <= termWidth {
		return
	}

	// Shrink from right to left, skipping "state" (keep it readable)
	overflow := total - termWidth
	for i := len(cols) - 1; i >= 0; i-- {
		if overflow <= 0 {
			break
		}
		if cols[i].key == "state" {
			continue
		}
		minWidth := len(cols[i].header)
		if minWidth < 6 {
			minWidth = 6
		}
		canShrink := cols[i].width - minWidth
		if canShrink <= 0 {
			continue
		}
		shrink := canShrink
		if shrink > overflow {
			shrink = overflow
		}
		cols[i].width -= shrink
		overflow -= shrink
	}
}
