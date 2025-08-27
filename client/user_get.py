import requests

endpoint = "http://127.0.0.1:8080/user/get/1"

response = requests.get(endpoint).json()

print(response)