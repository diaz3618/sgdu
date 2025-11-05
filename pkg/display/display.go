package display

import (
	"fmt"
	"strings"
)

const (
	Reset = "\033[0m"
	Bold  = "\033[1m"
	Dim   = "\033[2m"

	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"

	BrightRed     = "\033[91m"
	BrightGreen   = "\033[92m"
	BrightYellow  = "\033[93m"
	BrightBlue    = "\033[94m"
	BrightMagenta = "\033[95m"
	BrightCyan    = "\033[96m"
	BrightWhite   = "\033[97m"

	BgRed     = "\033[41m"
	BgGreen   = "\033[42m"
	BgYellow  = "\033[43m"
	BgBlue    = "\033[44m"
	BgMagenta = "\033[45m"
	BgCyan    = "\033[46m"
)

const (
	BoxTopLeft     = "╭"
	BoxTopRight    = "╮"
	BoxBottomLeft  = "╰"
	BoxBottomRight = "╯"
	BoxHorizontal  = "─"
	BoxVertical    = "│"
	BoxTeeLeft     = "├"
	BoxTeeRight    = "┤"
	BoxCross       = "┼"
	BoxTeeDown     = "┬"
	BoxTeeUp       = "┴"
)

const (
	BlockFull        = "█"
	BlockSevenEighths = "▉"
	BlockThreeQuarters = "▊"
	BlockFiveEighths = "▋"
	BlockHalf        = "▌"
	BlockThreeEighths = "▍"
	BlockQuarter     = "▎"
	BlockOneEighth   = "▏"
	BlockEmpty       = " "
)

func FormatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	
	units := []string{"KB", "MB", "GB", "TB", "PB", "EB"}
	return fmt.Sprintf("%.2f %s", float64(bytes)/float64(div), units[exp])
}

func GetUsageColor(percent float64) string {
	switch {
	case percent >= 90:
		return BrightRed
	case percent >= 75:
		return BrightYellow
	case percent >= 50:
		return Yellow
	default:
		return BrightGreen
	}
}

func CreateProgressBar(percent float64, width int) string {
	if width <= 0 {
		width = 20
	}
	
	filled := int(percent / 100.0 * float64(width))
	if filled > width {
		filled = width
	}
	
	bar := strings.Repeat(BlockFull, filled)
	empty := strings.Repeat(BlockEmpty, width-filled)
	
	color := GetUsageColor(percent)
	return fmt.Sprintf("%s%s%s%s", color, bar, Reset, empty)
}

func CreateBox(title string, content []string, width int) string {
	if width < 10 {
		width = 10
	}
	
	var lines []string

	titleLen := len(title)
	leftPad := (width - titleLen - 2) / 2
	rightPad := width - titleLen - 2 - leftPad
	
	topLine := fmt.Sprintf("%s%s%s %s%s %s%s%s",
		BrightCyan, BoxTopLeft,
		strings.Repeat(BoxHorizontal, leftPad),
		BrightWhite+Bold, title, BrightCyan,
		strings.Repeat(BoxHorizontal, rightPad),
		BoxTopRight+Reset)
	
	lines = append(lines, topLine)

	for _, line := range content {
		visibleLen := len(stripANSI(line))
		padding := width - visibleLen
		if padding < 0 {
			padding = 0
		}
		if visibleLen == 0 {
			padding -= 2
			if padding < 0 {
				padding = 0
			}
		}
		lines = append(lines, fmt.Sprintf("%s%s%s %s%s %s%s%s",
			BrightCyan, BoxVertical, Reset,
			line,
			strings.Repeat(" ", padding),
			BrightCyan, BoxVertical, Reset))
	}

	bottomLine := fmt.Sprintf("%s%s%s%s%s",
		BrightCyan, BoxBottomLeft,
		strings.Repeat(BoxHorizontal, width),
		BoxBottomRight, Reset)
	
	lines = append(lines, bottomLine)
	
	return strings.Join(lines, "\n")
}

func CreateHeader(text string) string {
	return fmt.Sprintf("\n%s%s╔═══════════════════════════════╗%s", BrightMagenta, Bold, Reset) +
		fmt.Sprintf("\n%s%s║  %-27s  ║%s", BrightMagenta, Bold, text, Reset) +
		fmt.Sprintf("\n%s%s╚═══════════════════════════════╝%s\n", BrightMagenta, Bold, Reset)
}

func CreateSeparator(width int, style string) string {
	var char string
	switch style {
	case "thick":
		char = "━"
	case "double":
		char = "═"
	case "dotted":
		char = "┈"
	default:
		char = BoxHorizontal
	}
	return fmt.Sprintf("%s%s%s", Dim, strings.Repeat(char, width), Reset)
}

func Colorize(text string, color string) string {
	return fmt.Sprintf("%s%s%s", color, text, Reset)
}

func stripANSI(str string) string {
	inEscape := false
	var result strings.Builder
	
	for i := 0; i < len(str); i++ {
		if str[i] == '\033' {
			inEscape = true
		} else if inEscape {
			if str[i] == 'm' {
				inEscape = false
			}
		} else {
			result.WriteByte(str[i])
		}
	}
	
	return result.String()
}

func CreateDiskIcon() string {
	return fmt.Sprintf("%s%s💾%s", BrightBlue, Bold, Reset)
}

func CreateBarChart(label string, value, max uint64, width int) string {
	barWidth := width - 40
	if barWidth < 10 {
		barWidth = 10
	}
	
	percent := 0.0
	if max > 0 {
		percent = float64(value) / float64(max) * 100
	}
	
	bar := CreateProgressBar(percent, barWidth)
	color := GetUsageColor(percent)
	
	return fmt.Sprintf("%-20s %s[%s] %s%5.1f%%%s %12s / %12s",
		Colorize(label, BrightWhite),
		Dim,
		bar,
		color+Bold,
		percent,
		Reset,
		Colorize(FormatBytes(value), BrightCyan),
		Colorize(FormatBytes(max), BrightBlue))
}
