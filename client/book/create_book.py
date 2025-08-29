import requests

endpoint = 'http://127.0.0.1:8080/book/create'

data = {
    "title": "animals",
    "summary": "this is political animal story",
    "pages": 1234,
    "CategoryID": 1
}

response = requests.post(endpoint, json=data) 

print(response.json())