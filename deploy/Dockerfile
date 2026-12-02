FROM scratch AS server
COPY bin/livedock-server /livedock-server
USER 10001:10001
ENTRYPOINT ["/livedock-server"]

FROM scratch AS mediamtx
COPY bin/mediamtx /mediamtx
COPY bin/livedock-server /livedock-health
USER 10002:10002
ENTRYPOINT ["/mediamtx", "/etc/mediamtx/mediamtx.yml"]
