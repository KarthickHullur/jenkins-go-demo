pipeline {
    agent any

    stages {

        stage('Build') {
            steps {
                bat 'go build'
            }
        }

        stage('Test') {
            steps {
                bat 'go test'
            }
        }

        stage('Run App') {
            steps {
                bat 'go run main.go'
            }
        }
    }
}