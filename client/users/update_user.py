import requests

endpoint = 'http://127.0.0.1:8080/user/update/2'

data = {
    "firstname": "ektor test for update"
}

response = requests.patch(endpoint, json=data) 

print(response.json())