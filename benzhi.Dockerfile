FROM golang:1.26.2

ENV GOTOOLCHAIN=local
WORKDIR /workspace

COPY go.mod ./
RUN go mod download

COPY . .
RUN go build ./...

EXPOSE 8080
CMD ["go", "run", "./cmd/habit-pulse"]
