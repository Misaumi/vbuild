FROM golang:1.27-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o /storing ./src

FROM alpine:3.24
COPY --from=build /storing /storing
CMD ["/storing"]
