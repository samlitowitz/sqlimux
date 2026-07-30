ARG TARGET_MODULE=github.com/samlitowitz/sqlimux

############################
# -- go-build
############################
FROM golang:1.24-alpine AS go-build

# Install Task
RUN sh -c "$(curl --location https://taskfile.dev/install.sh)" -- -d -b /usr/local/bin

WORKDIR $GOPATH/src/${TARGET_MODULE}
COPY . .

ENV GOBIN=/usr/local/bin
ENV GO111MODULE=on
RUN --mount=type=cache,mode=0755,target=/go/pkg/mod go mod download
RUN --mount=type=cache,mode=0755,target=/go/pkg/mod go mod verify

RUN task generate-options && \
    ./scripts/git-has-changes.sh && \
    task release

############################
# -- go-test
############################
FROM go-build AS go-test

RUN task generate-test-cases

WORKDIR $GOPATH/src/${TARGET_MODULE}

CMD [ "go", "test", "-v", "./test-cases/..." ]

############################
# -- go-test-dlv
############################
FROM go-test AS go-test-dlv

# Install delver
RUN --mount=type=cache,mode=0755,target=/go/bin go install github.com/go-delve/delve/cmd/dlv@latest \
  && cp /go/bin/dlv /usr/local/bin/dlv
