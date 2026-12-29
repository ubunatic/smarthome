FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /ha-cert .

FROM alpine:3.22
COPY --from=build /ha-cert /usr/local/bin/ha-cert
CMD ["ha-cert", "--daily", "03:00"]
