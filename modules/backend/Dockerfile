# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS build

# Set destination for COPY
WORKDIR /build

# Download any Go modules
COPY --link vendor /build/vendor

# Copy container source code
COPY --link cmd /build/cmd
COPY --link internal /build/internal
COPY --link pkg /build/pkg
COPY --link proto /build/proto

COPY --link go.mod /build/go.mod
COPY --link go.sum /build/go.sum

# Build
RUN CGO_ENABLED=0 GOOS=linux GOFLAGS=-mod=vendor go build -o /server ./cmd/app/main.go 

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /server /server
EXPOSE 8080

# Run
CMD ["/server"]
