# syntax=docker/dockerfile:1
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=0.1.0-dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildTime=${BUILD_TIME}" \
    -o /out/aiqas-api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/aiqas-api /aiqas-api
EXPOSE 8080
ENTRYPOINT ["/aiqas-api"]
