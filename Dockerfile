FROM golang:alpine

WORKDIR /app/

COPY goapp/ ./

RUN go mod download
RUN go build -o /app/app

CMD ["/app/app"]