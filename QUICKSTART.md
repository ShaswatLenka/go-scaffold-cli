# Quick Start Guide

## TL;DR

```bash
# Build
go build -o scaffold

# Run
./scaffold generate
```

## Quick Commands

### Build the Application
```bash
go build -o scaffold
```

### Run the Generator
```bash
./scaffold generate
```

### View Help
```bash
./scaffold --help
./scaffold generate --help
```

## Example Usage

### 1. Generate a Lambda Function

```bash
./scaffold generate
```

Then select:
- **Project Type**: Lambda Function
- **Runtime**: Python  
- **Function Name**: my-awesome-lambda

Result: A `my-awesome-lambda/` directory with:
- `lambda_function.py` - Main handler
- `requirements.txt` - Dependencies
- `tests/test_handler.py` - Unit tests
- `README.md` - Documentation

### 2. Generate a Spring Boot Application

```bash
./scaffold generate
```

Then select:
- **Project Type**: Java Application
- **Project Name**: my-spring-app

Result: A `my-spring-app/` directory with:
- `pom.xml` - Maven config
- `src/main/java/` - Application code
- `src/main/resources/` - Configuration
- `src/test/java/` - Tests
- `README.md` - Documentation

## What Gets Created?

### Lambda Function Structure
```
my-lambda/
├── lambda_function.py    # Handler with logging
├── requirements.txt      # boto3, pytest, moto
├── tests/
│   └── test_handler.py  # Unit tests
└── README.md            # Full documentation
```

### Spring Boot Structure
```
my-app/
├── pom.xml              # Maven + Spring Boot 3.2
├── src/
│   ├── main/
│   │   ├── java/com/example/myapp/
│   │   │   ├── Application.java
│   │   │   └── controller/
│   │   │       └── HelloController.java  # REST API
│   │   └── resources/
│   │       └── application.properties
│   └── test/
│       └── java/com/example/myapp/
│           └── ApplicationTests.java
└── README.md           # Full documentation
```

## Next Steps After Generation

### For Lambda Functions:
```bash
cd my-lambda
python -m venv venv
source venv/bin/activate
pip install -r requirements.txt
pytest tests/
```

### For Spring Boot Apps:
```bash
cd my-app
mvn clean install
mvn spring-boot:run
curl http://localhost:8080/api/hello
```

## Tips

- Use **↑/↓** or **j/k** to navigate
- Press **Enter** to select
- Press **Esc** to cancel
- Project names are auto-converted to lowercase with dashes

## Troubleshooting

**Binary not executable?**
```bash
chmod +x scaffold
```

**Templates not found?**
```bash
go build -o scaffold
```

**Want to add to PATH?**
```bash
sudo mv scaffold /usr/local/bin/
```

---

For full documentation, see [README.md](README.md)
