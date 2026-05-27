# Jenkins Go CI/CD Pipeline Project

## Overview
This project demonstrates a simple CI pipeline using Jenkins and Go.

The pipeline automatically:
- Clones code from GitHub
- Builds the Go application
- Runs automated tests
- Executes the application

---

## Technologies Used
- Go
- Jenkins
- Git
- GitHub

---

## Project Structure

jenkins-go-demo/
│
├── main.go
├── main_test.go
├── Jenkinsfile
├── go.mod
└── README.md

---

## Jenkins Pipeline Stages

1. Build Stage
```bash
go build
