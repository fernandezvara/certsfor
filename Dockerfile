# The cfd binary is built (static, CGO_ENABLED=0) by goreleaser and copied in.
# distroless/static includes CA certificates and runs as a non-root user (65532).
FROM gcr.io/distroless/static-debian12:nonroot

ENV HOME=/home/nonroot

COPY cfd /usr/local/bin/cfd

# cfd variables
ENV CFD_CONFIG=${HOME}/.cfd/config.yaml
ENV CFD_DB_TYPE=""
ENV CFD_DB_CONNECTION=""
ENV CFD_API_ENABLED=""
ENV CFD_API_ADDR=""
ENV CFD_LOG_ACCESS=""
ENV CFD_LOG_ERROR=""
ENV CFD_LOG_DEBUG=""
ENV CFD_TLS_CA=""
ENV CFD_TLS_CERT=""
ENV CFD_TLS_KEY=""
ENV CFD_TLS_FORCE=""
ENV CFD_CA_ID=""

USER nonroot:nonroot
WORKDIR /home/nonroot

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/cfd"]
CMD ["--help"]
