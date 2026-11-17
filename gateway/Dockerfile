FROM golang:1.25-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
COPY --from=auth go.mod /auth/go.mod
RUN go mod download
COPY --from=auth *.go /auth/
COPY src ./src
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/gateway ./src

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
RUN adduser -D -H -s /sbin/nologin gateway
COPY --from=build /out/gateway /usr/local/bin/gateway
USER gateway
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["gateway"]
