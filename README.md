# golang-day16-summary-of-day1to15

A simple REST API in go using --Gorilla mux-- and --mysql-- for managing users.
It supports basics CRUD operations : Create , Read , Update , Delete.

## Features 
--Connect to mysql using 'Database/mysql' and 'go-sql-driver/mysql'
--RESTful endpoints with Gorilla mux
--CRUD operations on 'users' table
--Environment based configuration

## setup instructions 
1. Install Dependencies
```bash
go get github.com/go-sql-driver/mysql
go get github.com/gorilla/mux

2. Login into mysql and run 
 --CREATE DATABASE userdb;

--USE userdb;

--CREATE TABLE users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE
);

3. Set environment variables
  --$env:DB_User="root"
    $env:DB_Password="yourpassword"
    $env:DB_Name="userdb"
    $env:DB_Host="localhost"
    $env:port="8080"

     Replace yourpassword with your actual MySQL password.

4. Run the server

After running the server you should visible 
    Connecting as user="root" host="localhost" db="userdb"
    server running on port: 8080

5. After running of the code you can store values to the database, display the database and see the data , Delete the data
  -- you can do all this things through inserting the values 
for create user:
        curl -X POST -H "Content-Type: application/json" ^
        -d "{\"name\":\"Akash\", \"email\":\"akash@gmail.com\"}" ^
        http://localhost:8080/users

  --displaying the data
     Getallusers:
        curl http://localhost:8080/users

  --updating the data
   updateuser:
        curl -X PUT http://localhost:8080/users/1 ^
        -H "Content-Type: application/json" ^
        -d "{\"name\":\"Akash Updated\",\"email\":\"akash.new@example.com\"}"

  --deleting the data
   Delete user:
        curl -X DELETE http://localhost:8080/users/1


##  License
This project is licensed under the GNU License.

##  Contributing
Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.

##  Contact
Developed by Akash.  
If you have any questions or suggestions, feel free to contact.