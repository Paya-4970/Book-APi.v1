import requests

endpoint = 'http://127.0.0.1:8080/book/update/2'

data = {
    "title": "animals patch test",
    "CategoryID":1
}

response = requests.patch(endpoint, json=data) 

print(response.json())