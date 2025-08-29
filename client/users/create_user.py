import requests

endpoint = 'http://127.0.0.1:8080/user/create'

data = {
    "firstname": "ektor",
    "lastname": "jigar",
    "phone": "09353974081",
    "email": "ek@gmail.com",
    "active_plan": True
}

response = requests.post(endpoint, json=data) 

print(response.json())