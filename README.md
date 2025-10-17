# Project Scaffold CLI

🏗️ A powerful CLI tool to generate project scaffolds interactively using Go, Cobra, Viper, and Bubbletea.

## Features

- 🎨 **Interactive TUI**: Beautiful terminal interface using Bubbletea
- 🚀 **Quick Scaffolding**: Generate complete project structures in seconds
- 📦 **Embedded Templates**: All templates are embedded in the binary
- 🔧 **Multiple Project Types**: Support for Lambda Functions and Java Applications
- ⚡ **Zero Config**: Works out of the box with sensible defaults

## Supported Project Types

### 1. Lambda Function
- **Runtime**: Python
- **Includes**: 
  - Lambda handler function
  - Requirements.txt with common dependencies
  - Unit tests with pytest
  - Comprehensive README
  - Deployment instructions

### 2. Java Application
- **Framework**: Spring Boot
- **Includes**:
  - Maven project structure (pom.xml)
  - Main application class
  - REST controller with sample endpoints
  - Application properties
  - Unit tests
  - Comprehensive README

## Prerequisites

- Go 1.21 or higher
- Git (for version control)

## Installation

### Option 1: Build from Source

1. Clone the repository:
```bash
git clone https://github.com/yourusername/project-scaffold-cli.git
cd project-scaffold-cli
```

2. Install dependencies:
```bash
go mod download
```

3. Build the binary:
```bash
go build -o scaffold
```

4. (Optional) Install globally:
```bash
go install
```
Or move the binary to your PATH:
```bash
sudo mv scaffold /usr/local/bin/
```

### Option 2: Direct Install

```bash
go install github.com/yourusername/project-scaffold-cli@latest
```

## Usage

### Interactive Mode

Simply run the generate command to start the interactive wizard:

```bash
./scaffold generate
```

Or if installed globally:

```bash
scaffold generate
```

### Step-by-Step Process

1. **Start the generator**:
   ```bash
   ./scaffold generate
   ```

2. **Answer the questions**:
   - Select project type (Lambda Function or Java Application)
   - Choose runtime (if applicable)
   - Enter project name

3. **Project generation**:
   - The tool will create a new directory with your project name
   - All files and folders will be generated based on your selections

### Example Session

```
🏗️  Project Scaffold Generator

What do you want to build today?

❯ Lambda Function
  Java Application

↑/↓: navigate • enter: select • esc: cancel

---

✓ What do you want to build today? Lambda Function

Select runtime:

❯ Python

↑/↓: navigate • enter: select • esc: cancel

---

✓ What do you want to build today? Lambda Function
✓ Select runtime: Python

Enter Lambda function name:
my-awesome-lambda█

enter: confirm • esc: cancel

---

🚀 Generating project scaffold...
  ✓ Created lambda_function.py
  ✓ Created requirements.txt
  ✓ Created README.md
  ✓ Created tests/test_handler.py

✅ Project 'my-awesome-lambda' successfully generated!
📁 Location: ./my-awesome-lambda

Happy coding! 🎉
```

## Generated Project Structures

### Lambda Function (Python)

```
my-lambda/
├── lambda_function.py  # Main Lambda handler
├── requirements.txt    # Python dependencies
├── tests/
│   └── test_handler.py # Unit tests
└── README.md          # Project documentation
```

### Java Application (Spring Boot)

```
my-app/
├── pom.xml            # Maven configuration
├── src/
│   ├── main/
│   │   ├── java/com/example/myapp/
│   │   │   ├── Application.java
│   │   │   └── controller/
│   │   │       └── HelloController.java
│   │   └── resources/
│   │       └── application.properties
│   └── test/
│       └── java/com/example/myapp/
│           └── ApplicationTests.java
└── README.md          # Project documentation
```

## Development

### Project Structure

```
project-scaffold-cli/
├── main.go                    # Entry point
├── cmd/
│   ├── root.go               # Root command
│   └── generate.go           # Generate command
├── internal/
│   ├── tui/
│   │   └── form.go          # Bubbletea TUI
│   ├── generator/
│   │   └── generator.go     # Project generation logic
│   └── templates/
│       ├── templates.go     # Embedded templates
│       ├── lambda-python/   # Lambda templates
│       └── spring-boot/     # Spring Boot templates
├── go.mod                    # Go modules
└── README.md                 # This file
```

### Adding New Project Types

1. Create a new template directory under `internal/templates/`
2. Add template files with `.tmpl` extension
3. Update `templates.go` to include the new directory
4. Add the new project type to `internal/tui/form.go` questions
5. Implement generation logic in `internal/generator/generator.go`

### Running Tests

```bash
go test ./...
```

### Building for Different Platforms

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o scaffold-linux

# macOS
GOOS=darwin GOARCH=amd64 go build -o scaffold-macos

# Windows
GOOS=windows GOARCH=amd64 go build -o scaffold.exe
```

## Configuration

The tool uses Viper for configuration management. You can create a `.scaffold.yaml` file in your home directory:

```yaml
# Default settings
default_output_dir: ./projects
template_version: latest
```

## Keyboard Shortcuts

- **↑/↓** or **j/k**: Navigate options
- **Enter**: Select/Confirm
- **Esc** or **Ctrl+C**: Cancel/Exit

## Troubleshooting

### Binary not found after installation

Make sure `$GOPATH/bin` is in your PATH:

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

### Permission denied when running

Make the binary executable:

```bash
chmod +x scaffold
```

### Templates not found

This usually means the templates weren't properly embedded. Rebuild with:

```bash
go build -o scaffold
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

MIT License - see LICENSE file for details

## Acknowledgments

- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Viper](https://github.com/spf13/viper) - Configuration management
- [Bubbletea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Styling

## Roadmap

- [ ] Add more project types (Node.js, Go, React, etc.)
- [ ] Support for custom templates
- [ ] Configuration presets
- [ ] Template marketplace
- [ ] CI/CD pipeline templates
- [ ] Docker configuration generation
- [ ] Kubernetes manifests

## Support

If you encounter any issues or have questions, please file an issue on GitHub.

---

Made with ❤️ using Go, Cobra, Viper, and Bubbletea
