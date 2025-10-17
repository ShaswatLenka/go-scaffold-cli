package generator

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/yourusername/project-scaffold-cli/internal/templates"
)

// ProjectConfig holds the configuration for project generation
type ProjectConfig struct {
	ProjectType string
	Runtime     string
	ProjectName string
}

// TemplateData holds the data to be passed to templates
type TemplateData struct {
	ProjectName      string
	ProjectNameLower string
	Runtime          string
	ProjectType      string
}

// GenerateProject generates a project scaffold based on the configuration
func GenerateProject(config ProjectConfig) error {
	// Normalize project name
	projectName := strings.ReplaceAll(config.ProjectName, " ", "-")
	projectName = strings.ToLower(projectName)

	// Create project directory
	projectDir := filepath.Join(".", projectName)
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	// Prepare template data
	templateData := TemplateData{
		ProjectName:      config.ProjectName,
		ProjectNameLower: projectName,
		Runtime:          config.Runtime,
		ProjectType:      config.ProjectType,
	}

	// Determine which template to use
	var templateDir string
	switch config.ProjectType {
	case "Lambda Function":
		templateDir = templates.LambdaPythonDir
		return generateLambdaProject(projectDir, templateData, templateDir)
	case "Java Application":
		templateDir = templates.SpringBootDir
		return generateSpringBootProject(projectDir, templateData, templateDir)
	default:
		return fmt.Errorf("unsupported project type: %s", config.ProjectType)
	}
}

// generateLambdaProject generates a Lambda function project
func generateLambdaProject(projectDir string, data TemplateData, templateDir string) error {
	// Create directory structure
	testsDir := filepath.Join(projectDir, "tests")
	if err := os.MkdirAll(testsDir, 0755); err != nil {
		return fmt.Errorf("failed to create tests directory: %w", err)
	}

	// Files to generate
	files := map[string]string{
		"lambda_function.py.tmpl": "lambda_function.py",
		"requirements.txt.tmpl":   "requirements.txt",
		"README.md.tmpl":          "README.md",
		"test_handler.py.tmpl":    "tests/test_handler.py",
	}

	return generateFiles(projectDir, templateDir, files, data)
}

// generateSpringBootProject generates a Spring Boot project
func generateSpringBootProject(projectDir string, data TemplateData, templateDir string) error {
	// Create directory structure
	srcMainJava := filepath.Join(projectDir, "src", "main", "java", "com", "example", data.ProjectNameLower)
	srcMainResources := filepath.Join(projectDir, "src", "main", "resources")
	srcTestJava := filepath.Join(projectDir, "src", "test", "java", "com", "example", data.ProjectNameLower)
	controllerDir := filepath.Join(srcMainJava, "controller")

	dirs := []string{srcMainJava, srcMainResources, srcTestJava, controllerDir}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Files to generate
	files := map[string]string{
		"pom.xml.tmpl":              "pom.xml",
		"Application.java.tmpl":     filepath.Join("src", "main", "java", "com", "example", data.ProjectNameLower, "Application.java"),
		"HelloController.java.tmpl": filepath.Join("src", "main", "java", "com", "example", data.ProjectNameLower, "controller", "HelloController.java"),
		"application.properties.tmpl": filepath.Join("src", "main", "resources", "application.properties"),
		"README.md.tmpl":            "README.md",
		"ApplicationTests.java.tmpl": filepath.Join("src", "test", "java", "com", "example", data.ProjectNameLower, "ApplicationTests.java"),
	}

	return generateFiles(projectDir, templateDir, files, data)
}

// generateFiles generates files from templates
func generateFiles(projectDir, templateDir string, files map[string]string, data TemplateData) error {
	for templateFile, outputPath := range files {
		// Read template from embedded FS
		templatePath := filepath.Join(templateDir, templateFile)
		content, err := fs.ReadFile(templates.TemplateFS, templatePath)
		if err != nil {
			return fmt.Errorf("failed to read template %s: %w", templatePath, err)
		}

		// Parse and execute template
		tmpl, err := template.New(templateFile).Parse(string(content))
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", templateFile, err)
		}

		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return fmt.Errorf("failed to execute template %s: %w", templateFile, err)
		}

		// Write output file
		outputFilePath := filepath.Join(projectDir, outputPath)
		if err := os.WriteFile(outputFilePath, buf.Bytes(), 0644); err != nil {
			return fmt.Errorf("failed to write file %s: %w", outputFilePath, err)
		}

		fmt.Printf("  ✓ Created %s\n", outputPath)
	}

	return nil
}
