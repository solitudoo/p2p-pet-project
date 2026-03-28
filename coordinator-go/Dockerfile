FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod ./
COPY main.go ./
RUN go build -o coordinator .

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/coordinator /app/coordinator
EXPOSE 8081
CMD ["/app/coordinator"]
