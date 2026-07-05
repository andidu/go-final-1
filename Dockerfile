FROM ubuntu:latest

WORKDIR /app
COPY go-final-1 ./
COPY web ./web
CMD ["/app/go-final-1"]