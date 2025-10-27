# syntax=docker/dockerfile:1
FROM golang:1.25.3 AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /bin/swapi-go ./cmd/server

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /bin/swapi-go /bin/swapi-go
EXPOSE 6969
CMD ["/bin/swapi-go"]