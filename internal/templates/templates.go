package templates

import "embed"

// Embed template files
//go:embed all:lambda-python spring-boot
var TemplateFS embed.FS

// Template paths
const (
	LambdaPythonDir = "lambda-python"
	SpringBootDir   = "spring-boot"
)
