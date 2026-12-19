ARG TARGET_MODULE=github.com/samlitowitz/sqlimux

############################
# -- go-build
############################
FROM golang:1.27-alpine AS go-build

RUN apk add --no-cache --update curl git make build-base && \
    rm -rf /var/cache/apk/*

# Install Task
RUN sh -c "$(curl --location https://taskfile.dev/install.sh)" -- -d -b /usr/local/bin

WORKDIR $GOPATH/src/${TARGET_MODULE}
COPY . .

ENV GOBIN=/usr/local/bin
ENV GO111MODULE=on
RUN --mount=type=cache,mode=0755,target=/go/pkg/mod go mod download
RUN --mount=type=cache,mode=0755,target=/go/pkg/mod go mod verify

RUN task release

############################
# -- go-test
############################
FROM go-build AS go-test

WORKDIR $GOPATH/src/${TARGET_MODULE}

ENV CGO_ENABLED=1

CMD [ "go", "test", "-race", "-v", "./..." ]

############################
# -- go-test-dlv
############################
FROM go-test AS go-test-dlv

# Install delver
RUN --mount=type=cache,mode=0755,target=/go/bin go install github.com/go-delve/delve/cmd/dlv@latest
