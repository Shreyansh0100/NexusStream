FROM golang:1.23 AS build
WORKDIR /src
COPY go.* ./
COPY vendor ./vendor
COPY *.go ./
COPY web ./web
RUN CGO_ENABLED=0 go build -o /ns .
FROM scratch
COPY --from=build /ns /ns
ENTRYPOINT ["/ns"]
CMD ["serve","/data"]
