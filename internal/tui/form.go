package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Question types
type QuestionType int

const (
	SelectQuestion QuestionType = iota
	TextInputQuestion
)

// Question represents a form question
type Question struct {
	ID          string
	Text        string
	Type        QuestionType
	Options     []string
	Default     string
	Conditional func(answers map[string]string) bool
}

// FormModel represents the state of our interactive form
type FormModel struct {
	questions    []Question
	currentIndex int
	cursor       int
	Answers      map[string]string
	Finished     bool
	Cancelled    bool
	textInput    textinput.Model
	err          error
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1)

	questionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("86"))

	optionStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("212")).
			Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1)
)

// NewFormModel creates a new form model
func NewFormModel() FormModel {
	ti := textinput.New()
	ti.Placeholder = "Enter project name"
	ti.Focus()
	ti.CharLimit = 50
	ti.Width = 30

	questions := []Question{
		{
			ID:      "projectType",
			Text:    "What do you want to build today?",
			Type:    SelectQuestion,
			Options: []string{"Lambda Function", "Java Application"},
		},
		{
			ID:   "runtime",
			Text: "Select runtime:",
			Type: SelectQuestion,
			Options: []string{"Python"},
			Conditional: func(answers map[string]string) bool {
				return answers["projectType"] == "Lambda Function"
			},
		},
		{
			ID:   "projectName",
			Text: "Enter project name:",
			Type: TextInputQuestion,
			Conditional: func(answers map[string]string) bool {
				projectType := answers["projectType"]
				return projectType == "Java Application"
			},
		},
		{
			ID:   "projectName",
			Text: "Enter Lambda function name:",
			Type: TextInputQuestion,
			Conditional: func(answers map[string]string) bool {
				return answers["projectType"] == "Lambda Function"
			},
		},
	}

	return FormModel{
		questions: questions,
		Answers:   make(map[string]string),
		textInput: ti,
	}
}

// Init initializes the model
func (m FormModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles messages
func (m FormModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	// Find current visible question
	currentQuestion := m.getCurrentQuestion()
	if currentQuestion == nil {
		m.Finished = true
		return m, tea.Quit
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.Cancelled = true
			return m, tea.Quit

		case "enter":
			if currentQuestion.Type == SelectQuestion {
				// Save the selected option
				m.Answers[currentQuestion.ID] = currentQuestion.Options[m.cursor]
				m.cursor = 0
				m.currentIndex++

				// Check if we're done
				if m.getCurrentQuestion() == nil {
					m.Finished = true
					return m, tea.Quit
				}
			} else if currentQuestion.Type == TextInputQuestion {
				// Save the text input
				value := strings.TrimSpace(m.textInput.Value())
				if value != "" {
					m.Answers[currentQuestion.ID] = value
					m.currentIndex++
					m.textInput.SetValue("")

					// Check if we're done
					if m.getCurrentQuestion() == nil {
						m.Finished = true
						return m, tea.Quit
					}

					// Focus the text input for the next question if it's a text input
					nextQuestion := m.getCurrentQuestion()
					if nextQuestion != nil && nextQuestion.Type == TextInputQuestion {
						m.textInput.Focus()
						cmd = textinput.Blink
					}
				}
			}

		case "up", "k":
			if currentQuestion.Type == SelectQuestion && m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if currentQuestion.Type == SelectQuestion && m.cursor < len(currentQuestion.Options)-1 {
				m.cursor++
			}
		}
	}

	// Update text input if current question is text input
	if currentQuestion != nil && currentQuestion.Type == TextInputQuestion {
		m.textInput, cmd = m.textInput.Update(msg)
	}

	return m, cmd
}

// View renders the form
func (m FormModel) View() string {
	if m.Finished || m.Cancelled {
		return ""
	}

	var b strings.Builder

	// Header
	b.WriteString(titleStyle.Render("🏗️  Project Scaffold Generator"))
	b.WriteString("\n\n")

	// Show all answered questions
	for i := 0; i < m.currentIndex; i++ {
		q := m.questions[i]
		if q.Conditional != nil && !q.Conditional(m.Answers) {
			continue
		}
		answer := m.Answers[q.ID]
		b.WriteString(fmt.Sprintf("✓ %s %s\n", q.Text, lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Render(answer)))
	}

	if m.currentIndex > 0 {
		b.WriteString("\n")
	}

	// Current question
	currentQuestion := m.getCurrentQuestion()
	if currentQuestion != nil {
		b.WriteString(questionStyle.Render(currentQuestion.Text))
		b.WriteString("\n\n")

		if currentQuestion.Type == SelectQuestion {
			// Render options
			for i, option := range currentQuestion.Options {
				cursor := " "
				if m.cursor == i {
					cursor = "❯"
					b.WriteString(fmt.Sprintf("%s %s\n", cursor, selectedStyle.Render(option)))
				} else {
					b.WriteString(fmt.Sprintf("%s %s\n", cursor, optionStyle.Render(option)))
				}
			}
		} else if currentQuestion.Type == TextInputQuestion {
			// Render text input
			b.WriteString(m.textInput.View())
			b.WriteString("\n")
		}
	}

	// Help text
	b.WriteString("\n")
	if currentQuestion != nil && currentQuestion.Type == SelectQuestion {
		b.WriteString(helpStyle.Render("↑/↓: navigate • enter: select • esc: cancel"))
	} else {
		b.WriteString(helpStyle.Render("enter: confirm • esc: cancel"))
	}

	return b.String()
}

// getCurrentQuestion returns the current question based on index and conditionals
func (m *FormModel) getCurrentQuestion() *Question {
	for i := m.currentIndex; i < len(m.questions); i++ {
		q := &m.questions[i]
		if q.Conditional == nil || q.Conditional(m.Answers) {
			m.currentIndex = i
			return q
		}
	}
	return nil
}
