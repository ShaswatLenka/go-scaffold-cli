
# my lambda function

AWS Lambda function written in Python Python.

## Overview

This Lambda function provides a basic scaffold for your serverless application.

## Project Structure

```
my lambda function/
├── lambda_function.py  # Main Lambda handler
├── requirements.txt    # Python dependencies
├── tests/             # Unit tests
│   └── test_handler.py
└── README.md          # This file
```

## Local Development

### Prerequisites

- Python 3.9 or higher
- pip (Python package manager)
- AWS CLI (optional, for deployment)

### Installation

1. Create a virtual environment:
```bash
python -m venv venv
source venv/bin/activate  # On Windows: venv\Scripts\activate
```

2. Install dependencies:
```bash
pip install -r requirements.txt
```

### Testing

Run unit tests:
```bash
pytest tests/
```

## Deployment

### Using AWS CLI

1. Create a deployment package:
```bash
pip install -r requirements.txt -t package/
cp lambda_function.py package/
cd package && zip -r ../function.zip . && cd ..
```

2. Deploy to AWS Lambda:
```bash
aws lambda create-function \
  --function-name my lambda function \
  --runtime python3.9 \
  --role YOUR_LAMBDA_EXECUTION_ROLE_ARN \
  --handler lambda_function.lambda_handler \
  --zip-file fileb://function.zip
```

### Using AWS SAM

Create a `template.yaml` file and deploy using:
```bash
sam build
sam deploy --guided
```

## Environment Variables

Configure the following environment variables in Lambda:

- `LOG_LEVEL`: Logging level (default: INFO)
- Add your custom variables here

## API Reference

### lambda_handler(event, context)

Main entry point for the Lambda function.

**Parameters:**
- `event` (dict): Event data passed to the function
- `context` (LambdaContext): Runtime information

**Returns:**
- dict: Response with statusCode and body

## License

MIT License
