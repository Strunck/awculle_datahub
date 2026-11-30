ARG SWAIR_VERSION

FROM cosmtrek/air:${SWAIR_VERSION}

RUN go install github.com/a-h/templ/cmd/templ@latest

ENTRYPOINT ["/go/bin/air", "-c", "air-in-pod.toml"]
# ENTRYPOINT ["/bin/sh"]