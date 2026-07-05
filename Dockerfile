FROM ubuntu:latest

WORKDIR /app
COPY go-final-1 ./
COPY web ./web
EXPOSE 7540
CMD ["/app/go-final-1"]