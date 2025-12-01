# ss-backend-challenge

Backend Golang Coding Test
Build a simple RESTful API in Golang that manages a list of users. Use MongoDB for persistence, JWT for authentication, and follow clean code practices.



## How  to test this Repo

Setup Enviorment
````
docker-compose up --build
````
to build go api on port 8080 and mongo db on port 27017

After Setup you can test with sample curl 

Create User 
````
curl --location 'http://localhost:8080/users' \
--header 'Content-Type: application/json' \
--header 'Cookie: session=8595d4ee-c5f7-4128-a454-80673db8a2a2.lGSfVILT6kh4Ix3mZRDUTxNFIho' \
--data-raw '{
    "name": "test",
    "email": "test@hotmail.com",
    "password": "123456789"
}'
````
Login with email password 
````
curl --location 'http://localhost:8080/auth/login' \
--header 'Content-Type: application/json' \
--header 'Cookie: session=8595d4ee-c5f7-4128-a454-80673db8a2a2.lGSfVILT6kh4Ix3mZRDUTxNFIho' \
--data-raw '{
    "email": "test@hotmail.com",
    "password": "123456789"
}'
````

## after you create user or login success 

you will get jwt token from response please set Header Request in fields 
'Authorization' with value 'Bearer {{token from response}} to validate jwt token pass for below api 

Get All user
````
curl --location 'http://localhost:8080/users' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiNjkyYzkwMDAyMjNhODNhNzkxNWZlOTc5IiwiZW1haWwiOiJ0ZXN0QGhvdG1haWwuY29tIiwiZXhwIjoxNzY0NjE0NTI4LCJpYXQiOjE3NjQ1MjgxMjh9.60n0gnA7skSRVlhaiJ8OwTQ15T7Jiq32c7-YxiTu14o' \
--header 'Cookie: session=8595d4ee-c5f7-4128-a454-80673db8a2a2.lGSfVILT6kh4Ix3mZRDUTxNFIho'
````

Get user by id
````
curl --location 'http://localhost:8080/users/692c6e643d1eb97970d82d18' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiNjkyYzZlNjQzZDFlYjk3OTcwZDgyZDE4IiwiZW1haWwiOiJ0ZXN0QGhvdG1haWwuY29tIiwiZXhwIjoxNzY0NjA2MjkzLCJpYXQiOjE3NjQ1MTk4OTN9.zdHWHReSReYlDQYZpEbqCtOQHyy06krlpzQjT1iVytw' \
--header 'Cookie: session=8595d4ee-c5f7-4128-a454-80673db8a2a2.lGSfVILT6kh4Ix3mZRDUTxNFIho'
````

Update Users by id
````
curl --location --request PUT 'http://localhost:8080/users' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiIiwiZW1haWwiOiJqb2huZG9lQGhvdG1haWwuY29tIiwiZXhwIjoxNzY0NTE5ODU4LCJpYXQiOjE3NjQ0MzM0NTh9.GxDSX2vasIQXOPKQOsFWeDMbQVBKiyW9qxkyYvwZcBY' \
--header 'Cookie: session=8595d4ee-c5f7-4128-a454-80673db8a2a2.lGSfVILT6kh4Ix3mZRDUTxNFIho' \
--data-raw '{
    "id": "692b15a4dcb8f6870dad082d",
    "email": "yeah@yahoo.com"
}'
````

Delete Users by id
````
curl --location --request DELETE 'http://localhost:8080/users/692b15a4dcb8f6870dad082d' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiIiwiZW1haWwiOiJqb2huZG9lQGhvdG1haWwuY29tIiwiZXhwIjoxNzY0NTE5ODU4LCJpYXQiOjE3NjQ0MzM0NTh9.GxDSX2vasIQXOPKQOsFWeDMbQVBKiyW9qxkyYvwZcBY' \
--header 'Cookie: session=8595d4ee-c5f7-4128-a454-80673db8a2a2.lGSfVILT6kh4Ix3mZRDUTxNFIho' \
--data ''
````

Hope you enjoy !

Thank you 