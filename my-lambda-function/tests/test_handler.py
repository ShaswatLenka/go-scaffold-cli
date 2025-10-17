
import json
import pytest
from lambda_function import lambda_handler

def test_lambda_handler_success():
    """Test successful Lambda execution"""
    event = {
        'test': 'data'
    }
    context = {}
    
    response = lambda_handler(event, context)
    
    assert response['statusCode'] == 200
    body = json.loads(response['body'])
    assert 'message' in body
    assert body['message'] == "Hello from my lambda function!"

def test_lambda_handler_with_empty_event():
    """Test Lambda with empty event"""
    event = {}
    context = {}
    
    response = lambda_handler(event, context)
    
    assert response['statusCode'] == 200
    body = json.loads(response['body'])
    assert 'message' in body
