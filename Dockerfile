FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go .
COPY api/ api/
COPY cmd/ cmd/
COPY internal/ internal/
COPY pkg/ pkg/
RUN CGO_ENABLED=0 go build -trimpath -o /controller .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /controller /controller
ENTRYPOINT ["/controller"]
CMD ["server", "--in-cluster"]
