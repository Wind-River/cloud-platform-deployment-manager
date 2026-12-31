# Build the manager binary
FROM golang:1.25.7 AS dlvbuilder

# Build delve debugger
RUN apt-get update && apt-get install -y git
RUN go install github.com/go-delve/delve/cmd/dlv@v1.25.2

# Build the manager binary
FROM dlvbuilder AS builder
ARG GOBUILD_GCFLAGS=""

WORKDIR /workspace
# Copy the Go Modules manifests
COPY go.mod go.mod
COPY go.sum go.sum
COPY api/hostconfig/go.mod api/hostconfig/go.mod
COPY api/hostconfig/go.sum api/hostconfig/go.sum
COPY go.work go.work
COPY go.work.sum go.work.sum

# Uncomment if you place private fork like gophercloud like "external" directory
# COPY external/ external/

# cache deps before building and copying source so that we don't need to re-download as much
# and so that source changes don't invalidate our downloaded layer
RUN go mod download

# Copy the go source
COPY cmd/ cmd/
COPY api/ api/
COPY common/ common/
COPY logger/ logger/
COPY platform/ platform/
COPY internal/ internal/
COPY scripts/ scripts/

# Build
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -gcflags "${GOBUILD_GCFLAGS}" -a -o manager cmd/main.go

# Use distroless as minimal base image to package the manager binary
# Refer to https://github.com/GoogleContainerTools/distroless for more details
FROM scratch AS production
WORKDIR /
COPY --from=builder /workspace/manager .

ENTRYPOINT ["/manager"]

# Copy the delve debugger into a debug image
FROM ubuntu:noble AS debug
WORKDIR /
RUN apt-get update && apt-get install -y tcpdump net-tools iputils-ping iproute2
COPY --from=dlvbuilder /go/bin/dlv /
COPY --from=builder /workspace/manager .
COPY --from=builder /workspace/scripts/dlv-wrapper.sh /

CMD ["/dlv-wrapper.sh", "/manager"]
