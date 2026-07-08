FROM golang:1.25.6

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY pkg ./pkg
COPY web ./web
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/go-final-1
CMD ["/app/go-final-1"]