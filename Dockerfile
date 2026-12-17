FROM --platform=$BUILDPLATFORM golang:1.26.12 AS build
ARG TARGETOS TARGETARCH
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
COPY internal ./internal
COPY cmd/pipeline ./cmd/pipeline
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build \
    -trimpath \
    -ldflags="-s -w" \
    -tags timetzdata \
    -o /pipeline \
    ./cmd/pipeline

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /pipeline /pipeline
ENTRYPOINT ["/pipeline"]
