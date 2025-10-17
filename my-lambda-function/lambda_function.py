
import json
import logging

logger = logging.getLogger()
logger.setLevel(logging.INFO)

def lambda_handler(event, context):
    """
    AWS Lambda function handler for my lambda function
    
    Args:
        event: Event data passed to the function
        context: Runtime information
        
    Returns:
        dict: Response object with statusCode and body
    """
    logger.info(f"Received event: {json.dumps(event)}")
    
    try:
        # TODO: Add your business logic here
        message = "Hello from my lambda function!"
        
        return {
            'statusCode': 200,
            'headers': {
                'Content-Type': 'application/json'
            },
            'body': json.dumps({
                'message': message,
                'event': event
            })
        }
    except Exception as e:
        logger.error(f"Error processing request: {str(e)}")
        return {
            'statusCode': 500,
            'body': json.dumps({
                'error': str(e)
            })
        }
