FROM golang:1.27.2 AS builder

WORKDIR /src

COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 go build -v -o /artorias ./cmd/artorias

FROM alpine:3.23 AS runtime

WORKDIR /usr/local/bin

COPY --from=builder /artorias ./artorias 

CMD ["./artorias"]