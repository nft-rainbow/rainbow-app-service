FROM golang:1.25.14-bookworm AS build-stage

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /rainbow-apps

# copy the binary from build stage
FROM gcr.io/distroless/base-debian11 AS build-release-stage

WORKDIR /
COPY --from=build-stage /rainbow-apps /rainbow-apps

USER nonroot:nonroot
EXPOSE 8080

CMD ["/rainbow-apps"]