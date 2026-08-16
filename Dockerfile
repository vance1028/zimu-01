# syntax=docker/dockerfile:1

# The build stage compiles a static binary. It also prepares the one writable
# directory the runtime stage needs: exporting writes its files into a temporary
# directory and reads them straight back, and a scratch image has no directory to
# write into unless one is put there on purpose.
FROM golang:1.22 AS build
ENV GOTOOLCHAIN=local \
    CGO_ENABLED=0 \
    TZ=UTC
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN go build -trimpath -ldflags="-s -w" -o /out/zimu ./cmd/zimu
RUN mkdir -p /out/tmp && touch /out/tmp/.keep

# The verify stage runs the same checks the project runs on a workstation.
FROM build AS verify
RUN test -z "$(gofmt -l .)"
RUN go vet ./...
RUN go test ./... -count=1

# The runtime stage carries nothing but the binary and that one directory.
FROM scratch AS runtime
COPY --from=build /out/zimu /zimu
COPY --from=build --chown=65532:65532 /out/tmp /tmp
ENV TMPDIR=/tmp
USER 65532:65532
ENTRYPOINT ["/zimu"]
CMD ["overview"]
