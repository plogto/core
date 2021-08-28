FROM golang:alpine

LABEL maintainer="Matt Rose <mattroseinbox@gmail.com>"

WORKDIR /app

COPY go.mod .

COPY go.sum .

RUN go mod download

COPY . .

ENV PORT 8080 

RUN go build

CMD ["./poster-core"]