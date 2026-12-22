FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /iml-youtube-provider .

FROM alpine:3.23

# Apply security updates newer than the base image
RUN apk upgrade --no-cache
RUN apk add --no-cache ffmpeg yt-dlp ca-certificates
COPY --from=build /iml-youtube-provider /usr/local/bin/iml-youtube-provider
EXPOSE 8080
ENTRYPOINT ["iml-youtube-provider"]
