# Stage 1: build the Go binary
FROM golang:1.27 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /vehicle-service .

# Stage 2: tiny runtime image with just the binary
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /vehicle-service /vehicle-service

EXPOSE 8080
ENTRYPOINT ["/vehicle-service"]