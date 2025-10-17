
package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/yourusername/project-scaffold-cli/internal/generator"
	"github.com/yourusername/project-scaffold-cli/internal/tui"
)

// generateCmd represents the generate command
var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate a new project scaffold",
	Long:  `Interactively generate a new project scaffold based on your selections.`,
	Run: func(cmd *cobra.Command, args []string) {
		runInteractiveForm()
	},
}

func init() {
	rootCmd.AddCommand(generateCmd)
}

func runInteractiveForm() {
	// Create the Bubbletea program
	p := tea.NewProgram(tui.NewFormModel())

	// Run the program and get the final model
	finalModel, err := p.Run()
	if err != nil {
		fmt.Printf("Error running interactive form: %v\n", err)
		os.Exit(1)
	}

	// Extract the form model and check if it was completed
	formModel, ok := finalModel.(tui.FormModel)
	if !ok {
		fmt.Println("Error: unexpected model type")
		os.Exit(1)
	}

	if formModel.Cancelled {
		fmt.Println("\nOperation cancelled.")
		return
	}

	if !formModel.Finished {
		return
	}

	// Generate the project based on user selections
	fmt.Println("\n🚀 Generating project scaffold...")
	
	config := generator.ProjectConfig{
		ProjectType: formModel.Answers["projectType"],
		Runtime:     formModel.Answers["runtime"],
		ProjectName: formModel.Answers["projectName"],
	}

	err = generator.GenerateProject(config)
	if err != nil {
		fmt.Printf("❌ Error generating project: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n✅ Project '%s' successfully generated!\n", config.ProjectName)
	fmt.Printf("📁 Location: ./%s\n", config.ProjectName)
	fmt.Println("\nHappy coding! 🎉")
}
