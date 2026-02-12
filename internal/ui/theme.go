// Package ui provides styled terminal output for pgwatch-copilot.
package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ── Color palette ───────────────────────────────────────────────────────────

var (
	ColorPrimary   = lipgloss.Color("#00D4AA") // teal/green – brand color
	ColorSecondary = lipgloss.Color("#7C3AED") // violet – accent
	ColorAccent    = lipgloss.Color("#38BDF8") // sky blue
	ColorSuccess   = lipgloss.Color("#22C55E") // green
	ColorWarning   = lipgloss.Color("#F59E0B") // amber
	ColorError     = lipgloss.Color("#EF4444") // red
	ColorDim       = lipgloss.Color("#6B7280") // gray-500
	ColorMuted     = lipgloss.Color("#9CA3AF") // gray-400
	ColorWhite     = lipgloss.Color("#F9FAFB") // gray-50
)

// ── Style primitives ────────────────────────────────────────────────────────

var (
	Bold        = lipgloss.NewStyle().Bold(true)
	Dim         = lipgloss.NewStyle().Foreground(ColorDim)
	Muted       = lipgloss.NewStyle().Foreground(ColorMuted)
	Primary     = lipgloss.NewStyle().Foreground(ColorPrimary)
	Secondary   = lipgloss.NewStyle().Foreground(ColorSecondary)
	Accent      = lipgloss.NewStyle().Foreground(ColorAccent)
	Success     = lipgloss.NewStyle().Foreground(ColorSuccess)
	Warning     = lipgloss.NewStyle().Foreground(ColorWarning)
	ErrorStyle  = lipgloss.NewStyle().Foreground(ColorError)
	WhiteStyle  = lipgloss.NewStyle().Foreground(ColorWhite)
)

// ── Composite styles ────────────────────────────────────────────────────────

var (
	// Title is used for section headings.
	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPrimary).
		MarginBottom(1)

	// Subtitle is used for secondary headings.
	Subtitle = lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorAccent)

	// BoxStyle wraps content in a bordered box.
	BoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorPrimary).
		Padding(1, 2)

	// InfoBox for informational content.
	InfoBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorAccent).
		Padding(0, 2)

	// WarningBox for warnings.
	WarningBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorWarning).
		Padding(0, 2)

	// ErrorBox for errors.
	ErrorBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorError).
		Padding(0, 2)

	// SuccessBox for success messages.
	SuccessBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorSuccess).
		Padding(0, 2)

	// KeyValue is for key:value display.
	KeyStyle   = lipgloss.NewStyle().Foreground(ColorMuted).Width(18)
	ValueStyle = lipgloss.NewStyle().Foreground(ColorWhite)

	// Prompt style for the REPL.
	PromptStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPrimary)

	PromptDBStyle = lipgloss.NewStyle().
		Foreground(ColorSecondary)

	// StatusDot indicators.
	DotOK   = Success.Render("●")
	DotWarn = Warning.Render("●")
	DotErr  = ErrorStyle.Render("●")
	DotOff  = Dim.Render("○")
)

// ── Helper functions ────────────────────────────────────────────────────────

// Banner renders the application banner.
func Banner(version string) string {
	logo := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPrimary).
		Render(`
    ██████╗  ██████╗ ██╗    ██╗ █████╗ ████████╗ ██████╗██╗  ██╗
    ██╔══██╗██╔════╝ ██║    ██║██╔══██╗╚══██╔══╝██╔════╝██║  ██║
    ██████╔╝██║  ███╗██║ █╗ ██║███████║   ██║   ██║     ███████║
    ██╔═══╝ ██║   ██║██║███╗██║██╔══██║   ██║   ██║     ██╔══██║
    ██║     ╚██████╔╝╚███╔███╔╝██║  ██║   ██║   ╚██████╗██║  ██║
    ╚═╝      ╚═════╝  ╚══╝╚══╝ ╚═╝  ╚═╝   ╚═╝    ╚═════╝╚═╝  ╚═╝`)

	subtitle := lipgloss.NewStyle().
		Foreground(ColorAccent).
		Italic(true).
		Render("           AI Copilot for PostgreSQL Monitoring")

	ver := Dim.Render(fmt.Sprintf("                         v%s", version))

	return fmt.Sprintf("%s\n%s\n%s\n", logo, subtitle, ver)
}

// KV formats a key-value pair for display.
func KV(key, value string) string {
	return fmt.Sprintf("  %s %s", KeyStyle.Render(key+":"), ValueStyle.Render(value))
}

// StatusLine formats a status item with a dot indicator.
func StatusLine(ok bool, key, valueOK, valueOff string) string {
	if ok {
		return fmt.Sprintf("  %s %s %s", DotOK, KeyStyle.Render(key+":"), Success.Render(valueOK))
	}
	return fmt.Sprintf("  %s %s %s", DotOff, KeyStyle.Render(key+":"), Muted.Render(valueOff))
}

// SectionHeader renders a styled section header.
func SectionHeader(icon, title string) string {
	return fmt.Sprintf("\n  %s %s", icon, Subtitle.Render(title))
}

// Bullet renders a bullet-point item.
func Bullet(text string) string {
	dot := Primary.Render("›")
	return fmt.Sprintf("  %s %s", dot, text)
}

// WarningBullet renders a warning bullet.
func WarningBullet(text string) string {
	dot := Warning.Render("⚠")
	return fmt.Sprintf("  %s %s", dot, text)
}

// ErrorBullet renders an error bullet.
func ErrorBullet(text string) string {
	dot := ErrorStyle.Render("✗")
	return fmt.Sprintf("  %s %s", dot, text)
}

// SuccessBullet renders a success bullet.
func SuccessBullet(text string) string {
	dot := Success.Render("✓")
	return fmt.Sprintf("  %s %s", dot, text)
}

// Divider renders a horizontal line.
func Divider() string {
	return Dim.Render("  " + strings.Repeat("─", 60))
}

// Spinner returns a spinner animation frame (call in a loop).
func Spinner(frame int) string {
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	return Accent.Render(frames[frame%len(frames)])
}

// Table renders data as a formatted table.
func Table(headers []string, rows [][]string) string {
	if len(rows) == 0 {
		return Muted.Render("  (no data)")
	}

	// Calculate column widths
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Cap column widths
	for i := range widths {
		if widths[i] > 40 {
			widths[i] = 40
		}
		widths[i] += 2 // padding
	}

	var sb strings.Builder

	// Header
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(ColorAccent)
	dimBorder := lipgloss.NewStyle().Foreground(ColorDim)

	sb.WriteString("  ")
	for i, h := range headers {
		sb.WriteString(headerStyle.Render(padRight(h, widths[i])))
	}
	sb.WriteString("\n  ")
	for i := range headers {
		sb.WriteString(dimBorder.Render(strings.Repeat("─", widths[i])))
	}
	sb.WriteString("\n")

	// Rows
	for _, row := range rows {
		sb.WriteString("  ")
		for i, cell := range row {
			if i < len(widths) {
				sb.WriteString(padRight(cell, widths[i]))
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	return s + strings.Repeat(" ", width-len(s))
}

// FormatBytes formats a byte count into a human-readable string.
func FormatBytes(b float64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1f GB", b/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.1f MB", b/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.1f KB", b/(1<<10))
	default:
		return fmt.Sprintf("%.0f B", b)
	}
}

// FormatNumber formats a number with comma separators.
func FormatNumber(n float64) string {
	if n < 1000 {
		return fmt.Sprintf("%.0f", n)
	}
	s := fmt.Sprintf("%.0f", n)
	var result []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, byte(c))
	}
	return string(result)
}

// PromptText renders the REPL prompt.
func PromptText(dbName string) string {
	prompt := PromptStyle.Render("pgwatch-copilot")
	if dbName != "" {
		prompt += " " + PromptDBStyle.Render("["+dbName+"]")
	}
	prompt += Primary.Render(" ❯ ")
	return prompt
}

// PrintError prints a styled error message.
func PrintError(msg string) {
	fmt.Println("  " + ErrorStyle.Render("✗ "+msg))
}

// PrintSuccess prints a styled success message.
func PrintSuccess(msg string) {
	fmt.Println("  " + Success.Render("✓ "+msg))
}

// PrintWarning prints a styled warning message.
func PrintWarning(msg string) {
	fmt.Println("  " + Warning.Render("⚠ "+msg))
}

// PrintInfo prints a styled info message.
func PrintInfo(msg string) {
	fmt.Println("  " + Accent.Render("ℹ "+msg))
}

// AIResponseBox renders an AI response inside a single bordered box with word wrapping.
// Text flows naturally — no inner boxes, no per-line splitting.
func AIResponseBox(text string, maxWidth int) string {
	if maxWidth <= 0 {
		maxWidth = 90
	}
	// Inner content width = total - border (2) - padding (4)
	contentWidth := maxWidth - 6
	if contentWidth < 40 {
		contentWidth = 40
	}

	// Word-wrap the text to fit inside the box
	wrapped := wordWrap(text, contentWidth)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorAccent).
		Padding(1, 2).
		Width(maxWidth).
		Foreground(ColorWhite)

	return box.Render(wrapped)
}

// wordWrap breaks text into lines that fit within maxWidth, preserving existing
// paragraph breaks (blank lines) and wrapping long lines at word boundaries.
func wordWrap(text string, maxWidth int) string {
	paragraphs := strings.Split(text, "\n")
	var result strings.Builder

	for pi, para := range paragraphs {
		if pi > 0 {
			result.WriteString("\n")
		}
		para = strings.TrimRight(para, " \t")
		if para == "" {
			result.WriteString("\n")
			continue
		}

		words := strings.Fields(para)
		lineLen := 0
		for i, w := range words {
			wLen := len(w)
			if i == 0 {
				result.WriteString(w)
				lineLen = wLen
			} else if lineLen+1+wLen > maxWidth {
				result.WriteString("\n")
				result.WriteString(w)
				lineLen = wLen
			} else {
				result.WriteString(" ")
				result.WriteString(w)
				lineLen += 1 + wLen
			}
		}
	}

	return result.String()
}

// ── Elephant Mascot with Lightbulb ──────────────────────────────────────────

// Static elephant ASCII art (credit: Morfina)
var elephantArt = `                        *
                       /|\
                        |
    __                 (O)
    '. \                |
     '- \               |
      / /_         .---'
     / | \\,.\/--.//    )
     |  \//        )/  /
      \  ' ^ ^    /    )____.----..  6
       '.____.    .___/            \._)
          .\/.                      )
           '\                       /
           _/ \/    ).        )    (
          /#  .!    |        /\    /
          \  C// #  /'-----''/ #  /
       .   'C/ |    |    |   |    |
       \), .. .'OOO-'. ..'OOO'OOO-'. ..\(,`

// ElephantThinking returns the elephant with a dim bulb.
func ElephantThinking(frame int) string {
	elephantStyle := lipgloss.NewStyle().Foreground(ColorMuted)
	return elephantStyle.Render(elephantArt)
}

// ElephantIdea returns the elephant with a bright lightbulb.
func ElephantIdea() string {
	elephantStyle := lipgloss.NewStyle().Foreground(ColorAccent)
	return elephantStyle.Render(elephantArt)
}

// ElephantWaiting returns a styled elephant for loading/waiting states.
func ElephantWaiting(frame int) string {
	elephantStyle := lipgloss.NewStyle().Foreground(ColorDim)
	return elephantStyle.Render(elephantArt)
}

// ElephantBox wraps the elephant in a styled box with a message.
func ElephantBox(message string, showIdea bool) string {
	var style lipgloss.Style
	if showIdea {
		style = lipgloss.NewStyle().Foreground(ColorAccent)
	} else {
		style = lipgloss.NewStyle().Foreground(ColorMuted)
	}
	
	content := style.Render(elephantArt) + "\n\n" + Primary.Render(message)
	
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorPrimary).
		Padding(1, 2)
	
	return box.Render(content)
}

// ThinkingElephantSpinner returns a spinner with emoji elephant.
func ThinkingElephantSpinner(frame int) string {
	spinFrames := []string{
		"🐘 💭",
		"🐘 💭.",
		"🐘 💭..",
		"🐘 💭...",
		"🐘 💡",
		"🐘 💡✨",
	}
	return Accent.Render(spinFrames[frame%len(spinFrames)])
}

// PrintElephantThinking prints the thinking elephant with a message.
func PrintElephantThinking(message string) {
	fmt.Println(ElephantBox(message, false))
}

// PrintElephantIdea prints the elephant with a lightbulb idea.
func PrintElephantIdea(message string) {
	fmt.Println(ElephantBox(message, true))
}

// ElephantWithBanner returns a clean, professional banner with elephant mascot.
func ElephantWithBanner(version string) string {
	bulbColor := lipgloss.NewStyle().Foreground(ColorWarning).Bold(true)
	raysColor := lipgloss.NewStyle().Foreground(ColorPrimary)
	elephantColor := lipgloss.NewStyle().Foreground(ColorAccent)
	titleColor := lipgloss.NewStyle().Foreground(ColorPrimary).Bold(true)
	subtitleColor := lipgloss.NewStyle().Foreground(ColorMuted)
	versionColor := lipgloss.NewStyle().Foreground(ColorDim)

	banner := `
                    ` + bulbColor.Render(":") + `
                 ` + raysColor.Render("'.") + bulbColor.Render("  _  ") + raysColor.Render(".'") + `
                ` + raysColor.Render("-=") + bulbColor.Render("  (~)  ") + raysColor.Render("=-") + `
                 ` + raysColor.Render("'.") + bulbColor.Render("  #  ") + raysColor.Render(".'") + `
          ` + elephantColor.Render("__") + `         ` + bulbColor.Render("|") + `
          ` + elephantColor.Render("'. \\") + `       ` + bulbColor.Render("|") + `                ` + titleColor.Render("pgwatch-copilot") + `
          ` + elephantColor.Render(" '- \\      |") + `                ` + subtitleColor.Render("AI Copilot for PostgreSQL") + `
          ` + elephantColor.Render("  / /_     |   .----.") + `        ` + versionColor.Render("v"+version) + `
          ` + elephantColor.Render(" / | \\\\,.\\/--.//    )") + `
          ` + elephantColor.Render(" |  \\//        )/  /") + `
          ` + elephantColor.Render("  \\  ' ^ ^    /    )____.----..  6") + `
          ` + elephantColor.Render("   '.____.    .___/            \\._)") + `
          ` + elephantColor.Render("      .\\/." + "                      )") + `
          ` + elephantColor.Render("       '\\                       /") + `
          ` + elephantColor.Render("       _/ \\/    ).        )    (") + `
          ` + elephantColor.Render("      /#  .!    |        /\\    /") + `
          ` + elephantColor.Render("      \\  C// #  /'-----''/ #  /") + `
          ` + elephantColor.Render("   .   'C/ |    |    |   |    |") + `
          ` + elephantColor.Render("   \\), .. .'OOO-'. ..'OOO'OOO-'. ..\\(,") + `
`
	return banner
}

// CompactElephantSpinner returns a single-line elephant thinking animation.
func CompactElephantSpinner(frame int, message string) string {
	elephants := []string{
		"🐘 💭    ",
		"🐘 💭.   ",
		"🐘 💭..  ",
		"🐘 💭... ",
		"🐘 💭....",
		"🐘 💡    ",
		"🐘 💡*   ",
		"🐘 💡**  ",
	}
	return elephants[frame%len(elephants)] + " " + Muted.Render(message)
}
