pipeline {
    agent {
        kubernetes {
            yaml '''
apiVersion: v1
kind: Pod
spec:
  containers:
    - name: golang
      image: golang:1.25
      command:
        - cat
      tty: true
'''
        }
    }

    stages {
        stage('Checkout') {
            steps {
                checkout scm
            }
        }

        stage('Verify Go') {
            steps {
                container('golang') {
                    sh 'go version'
                }
            }
        }

        stage('Download Dependencies') {
            steps {
                container('golang') {
                    sh 'go mod download'
                }
            }
        }

        stage('Test') {
            steps {
                container('golang') {
                    sh 'go test ./...'
                }
            }
        }

        stage('Build') {
            steps {
                container('golang') {
                    sh 'go build -o pod-event-logger .'
                }
            }
        }
    }
}