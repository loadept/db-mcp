# build stage
FROM golang:1.25-alpine3.22 AS build-stage

RUN apk add --no-cache git 

WORKDIR /app

ENV CGO_ENABLED=0
ARG VERSION=dev

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -ldflags="-s -w -X main.VERSION=${VERSION}" \
    -o db-mcp .

# runtime stage
FROM alpine:3.22

RUN addgroup -S appgroup && \
    adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=build-stage /app/db-mcp .

RUN chown appuser:appgroup /app/db-mcp

USER appuser

ENTRYPOINT [ "./db-mcp" ]
CMD [ "-version" ]
