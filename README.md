
# yards management

1. create database
```bash
    CREATE DATABASE <database name>;
    CREATE USER <username db> WITH PASSWORD '<your password>';
    ALTER ROLE <username db> SET client_encoding TO 'utf8';
    ALTER ROLE <username db> SET default_transaction_isolation TO 'read committed';
    ALTER ROLE <username db> SET timezone TO 'UTC';
    GRANT ALL PRIVILEGES ON DATABASE <database name> TO <username db>;
```
2. change .Env to your credential Env
```bash
    APP_PORT=<port>
    DB_HOST=<host>
    DB_USER=<db user>
    DB_PASSWORD=<db password>
    DB_NAME=<db name>
    DB_PORT=<db port>
```
## Before Run

export go 

```bash
   export GOROOT=/usr/local/go
   export GOPATH=$HOME/go-projects
   export PATH=$GOPATH/bin:$GOROOT/bin:$PATH
```

after that please run 
```bash
    go mod tidy
    go run main.go
```
or using air 
```bash 
    go mod tidy
    air
```

## ERD
![Alt text](./ERD.png?raw=true "ERD Yards")