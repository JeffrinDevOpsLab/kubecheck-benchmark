FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /kubecheck ./cmd/kubecheck

FROM alpine:3.23
RUN adduser -D -u 10001 bench
COPY --from=build /kubecheck /usr/local/bin/kubecheck
WORKDIR /work
USER bench
ENTRYPOINT ["kubecheck"]
CMD ["--help"]
