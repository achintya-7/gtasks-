package components

import (
	"github.com/charmbracelet/lipgloss"
)

// Cyberpunk 2077 Color Palette
var (
	// Primary Colors
	CyberpunkBlack     = lipgloss.Color("0")   // Pure black
	CyberpunkYellow    = lipgloss.Color("226") // Bright yellow (#FFFF00)
	CyberpunkNeonBlue  = lipgloss.Color("45")  // Cyan/Neon blue (#00FFFF)
	CyberpunkNeonGreen = lipgloss.Color("46")  // Bright green (#00FF00)

	// Accent Colors
	CyberpunkDarkGray  = lipgloss.Color("235") // Dark gray background
	CyberpunkGray      = lipgloss.Color("240") // Medium gray
	CyberpunkLightGray = lipgloss.Color("250") // Light gray text

	// Status Colors
	CyberpunkRed    = lipgloss.Color("196") // Bright red for errors
	CyberpunkOrange = lipgloss.Color("208") // Orange for warnings
)

// Base Styles
var (
	// Container Styles
	ContainerStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(CyberpunkNeonBlue).
			Padding(1, 2).
			Background(CyberpunkBlack).
			Foreground(CyberpunkNeonGreen)

	WindowStyle = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(CyberpunkYellow).
			Padding(1, 2).
			Background(CyberpunkDarkGray).
			Foreground(CyberpunkNeonGreen)

	PanelStyle = lipgloss.NewStyle().
			Border(lipgloss.ThickBorder()).
			BorderForeground(CyberpunkNeonBlue).
			Padding(0, 1).
			Background(CyberpunkBlack)

	// Text Styles
	TitleStyle = lipgloss.NewStyle().
			Foreground(CyberpunkYellow).
			Background(CyberpunkBlack).
			Bold(true).
			Padding(0, 1)

	HeadingStyle = lipgloss.NewStyle().
			Foreground(CyberpunkNeonBlue).
			Bold(true).
			MarginTop(1).
			MarginBottom(1)

	NormalTextStyle = lipgloss.NewStyle().
			Foreground(CyberpunkNeonGreen).
			Background(CyberpunkBlack)

	DimTextStyle = lipgloss.NewStyle().
			Foreground(CyberpunkGray).
			Background(CyberpunkBlack)

	HighlightStyle = lipgloss.NewStyle().
			Foreground(CyberpunkBlack).
			Background(CyberpunkYellow).
			Bold(true)

	// Button Styles
	ButtonStyle = lipgloss.NewStyle().
			Foreground(CyberpunkBlack).
			Background(CyberpunkYellow).
			Bold(true).
			Padding(0, 2).
			MarginRight(1)

	ButtonActiveStyle = lipgloss.NewStyle().
				Foreground(CyberpunkBlack).
				Background(CyberpunkNeonBlue).
				Bold(true).
				Padding(0, 2).
				MarginRight(1)

	ButtonInactiveStyle = lipgloss.NewStyle().
				Foreground(CyberpunkGray).
				Background(CyberpunkDarkGray).
				Padding(0, 2).
				MarginRight(1)

	// List Styles
	ListItemStyle = lipgloss.NewStyle().
			Foreground(CyberpunkNeonGreen).
			Background(CyberpunkBlack).
			PaddingLeft(1)

	ListItemSelectedStyle = lipgloss.NewStyle().
				Foreground(CyberpunkBlack).
				Background(CyberpunkYellow).
				Bold(true).
				PaddingLeft(1)

	ListItemActiveStyle = lipgloss.NewStyle().
				Foreground(CyberpunkBlack).
				Background(CyberpunkNeonBlue).
				Bold(true).
				PaddingLeft(1)

	// Status Styles
	SuccessStyle = lipgloss.NewStyle().
			Foreground(CyberpunkNeonGreen).
			Bold(true)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(CyberpunkRed).
			Bold(true).
			Background(CyberpunkBlack)

	WarningStyle = lipgloss.NewStyle().
			Foreground(CyberpunkOrange).
			Bold(true)

	InfoStyle = lipgloss.NewStyle().
			Foreground(CyberpunkNeonBlue).
			Bold(true)

	// Form Styles
	InputStyle = lipgloss.NewStyle().
			Foreground(CyberpunkNeonGreen).
			Background(CyberpunkDarkGray).
			Border(lipgloss.NormalBorder()).
			BorderForeground(CyberpunkNeonBlue).
			Padding(0, 1)

	InputFocusedStyle = lipgloss.NewStyle().
				Foreground(CyberpunkYellow).
				Background(CyberpunkDarkGray).
				Border(lipgloss.ThickBorder()).
				BorderForeground(CyberpunkYellow).
				Padding(0, 1)

	LabelStyle = lipgloss.NewStyle().
			Foreground(CyberpunkNeonBlue).
			Bold(true).
			MarginRight(1)

	// Special Effects
	GlitchStyle = lipgloss.NewStyle().
			Foreground(CyberpunkNeonBlue).
			Background(CyberpunkNeonGreen).
			Bold(true)

	ScanlineStyle = lipgloss.NewStyle().
			Foreground(CyberpunkNeonGreen).
			Background(CyberpunkBlack)

	// Border Styles
	CyberBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(CyberpunkNeonBlue).
			Padding(1)

	CyberBorderThick = lipgloss.NewStyle().
				Border(lipgloss.ThickBorder()).
				BorderForeground(CyberpunkYellow).
				Padding(1)

	// Divider
	DividerStyle = lipgloss.NewStyle().
			Foreground(CyberpunkNeonBlue).
			SetString("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// Checkbox Styles
	CheckboxStyle = lipgloss.NewStyle().
			Foreground(CyberpunkNeonGreen)

	CheckboxCheckedStyle = lipgloss.NewStyle().
				Foreground(CyberpunkYellow).
				Bold(true)

	CheckboxUncheckedStyle = lipgloss.NewStyle().
				Foreground(CyberpunkGray)
)

// Helper function to create a cyberpunk-style header
func CyberHeader(text string) string {
	return TitleStyle.
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(CyberpunkNeonBlue).
		MarginBottom(1).
		Render(text)
}

// Helper function to create a footer with keybindings
func CyberFooter(keys string) string {
	return lipgloss.NewStyle().
		Foreground(CyberpunkGray).
		Background(CyberpunkBlack).
		MarginTop(1).
		Padding(0, 1).
		Render(keys)
}

// Helper function to create a status bar
func CyberStatusBar(text string, isActive bool) string {
	style := DimTextStyle
	if isActive {
		style = InfoStyle
	}
	return style.
		Border(lipgloss.NormalBorder(), true, false, false, false).
		BorderForeground(CyberpunkNeonBlue).
		Padding(0, 1).
		Render(text)
}

// Helper function to create a loading spinner style
func CyberSpinnerStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(CyberpunkNeonBlue).
		Bold(true)
}
