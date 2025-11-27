FROM golang:latest as base

FROM base as dev

RUN curl -sSfL https://raw.githubusercontent.com/cosmtrek/air/master/install.sh | sh -s -- -b $(go env GOPATH)/bin

RUN apt-get update && apt-get install -y git && \
    go install github.com/ddollar/forego@latest && \
    apt-get clean && rm -rf /var/lib/apt/lists/*

WORKDIR /opt/app/api
CMD ["forego", "start"]
