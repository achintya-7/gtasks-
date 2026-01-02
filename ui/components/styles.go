package components

import (
	"github.com/charmbracelet/lipgloss"
)

// Color Palette (keeping the same colors, but cleaner usage)
var (
	// Primary Colors
	ColorBlack    = lipgloss.Color("0")   // Pure black
	ColorYellow   = lipgloss.Color("226")  // Bright yellow
	ColorCyan     = lipgloss.Color("45")   // Cyan/Neon blue
	ColorGreen    = lipgloss.Color("46")   // Bright green

	// Accent Colors
	ColorDarkGray  = lipgloss.Color("235") // Dark gray
	ColorGray      = lipgloss.Color("240") // Medium gray
	ColorLightGray = lipgloss.Color("250") // Light gray text

	// Status Colors
	ColorRed    = lipgloss.Color("196") // Bright red for errors
	ColorOrange = lipgloss.Color("208") // Orange for warnings
)

// Base Styles - btop-like minimal design
var (
	// Container Styles - no background for transparency
	ContainerStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(ColorCyan).
			Padding(1, 2).
			Foreground(ColorGreen)

	WindowStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(ColorCyan).
			Padding(1, 2).
			Foreground(ColorGreen)

	PanelStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(ColorCyan).
			Padding(0, 1).
			Foreground(ColorGreen)

	// Text Styles - clean and minimal
	TitleStyle = lipgloss.NewStyle().
			Foreground(ColorYellow).
			Bold(true).
			Padding(0, 1)

	HeadingStyle = lipgloss.NewStyle().
			Foreground(ColorCyan).
			Bold(true).
			MarginTop(1).
			MarginBottom(1)

	NormalTextStyle = lipgloss.NewStyle().
			Foreground(ColorGreen)

	DimTextStyle = lipgloss.NewStyle().
			Foreground(ColorGray)

	HighlightStyle = lipgloss.NewStyle().
			Foreground(ColorBlack).
			Background(ColorYellow).
			Bold(true)

	// Button Styles - minimal, btop-like
	ButtonStyle = lipgloss.NewStyle().
			Foreground(ColorBlack).
			Background(ColorYellow).
			Bold(true).
			Padding(0, 2).
			MarginRight(1)

	ButtonActiveStyle = lipgloss.NewStyle().
			Foreground(ColorBlack).
			Background(ColorCyan).
			Bold(true).
			Padding(0, 2).
			MarginRight(1)

	ButtonInactiveStyle = lipgloss.NewStyle().
			Foreground(ColorGray).
			Padding(0, 2).
			MarginRight(1)

	// List Styles - clean selection
	ListItemStyle = lipgloss.NewStyle().
			Foreground(ColorGreen).
			PaddingLeft(1)

	ListItemSelectedStyle = lipgloss.NewStyle().
			Foreground(ColorBlack).
			Background(ColorYellow).
			Bold(true).
			PaddingLeft(1)

	ListItemActiveStyle = lipgloss.NewStyle().
			Foreground(ColorBlack).
			Background(ColorCyan).
			Bold(true).
			PaddingLeft(1)

	// Status Styles
	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorGreen).
			Bold(true)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorRed).
			Bold(true)

	WarningStyle = lipgloss.NewStyle().
			Foreground(ColorOrange).
			Bold(true)

	InfoStyle = lipgloss.NewStyle().
			Foreground(ColorCyan).
			Bold(true)

	// Form Styles - minimal borders
	InputStyle = lipgloss.NewStyle().
			Foreground(ColorGreen).
			Border(lipgloss.NormalBorder()).
			BorderForeground(ColorCyan).
			Padding(0, 1)

	InputFocusedStyle = lipgloss.NewStyle().
			Foreground(ColorYellow).
			Border(lipgloss.NormalBorder()).
			BorderForeground(ColorYellow).
			Padding(0, 1)

	LabelStyle = lipgloss.NewStyle().
			Foreground(ColorCyan).
			Bold(true).
			MarginRight(1)

	// Divider - clean line
	DividerStyle = lipgloss.NewStyle().
			Foreground(ColorCyan).
			SetString("────────────────────────────────────────")

	// Checkbox Styles
	CheckboxStyle = lipgloss.NewStyle().
			Foreground(ColorGreen)

	CheckboxCheckedStyle = lipgloss.NewStyle().
			Foreground(ColorYellow).
			Bold(true)

	CheckboxUncheckedStyle = lipgloss.NewStyle().
			Foreground(ColorGray)
)

// Helper function to create a clean header (btop-style)
func Header(text string) string {
	return TitleStyle.
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(ColorCyan).
		MarginBottom(1).
		Render(text)
}

// Helper function to create a footer with keybindings
func Footer(keys string) string {
	return lipgloss.NewStyle().
		Foreground(ColorGray).
		MarginTop(1).
		Padding(0, 1).
		Render(keys)
}

// Helper function to create a status bar
func StatusBar(text string, isActive bool) string {
	style := DimTextStyle
	if isActive {
		style = InfoStyle
	}
	return style.
		Border(lipgloss.NormalBorder(), true, false, false, false).
		BorderForeground(ColorCyan).
		Padding(0, 1).
		Render(text)
}

// Helper function to create a loading spinner style
func SpinnerStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(ColorCyan).
		Bold(true)
}
