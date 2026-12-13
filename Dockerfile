FROM gcr.io/distroless/static:nonroot
ARG TARGETARCH
WORKDIR /
COPY --chmod=755 bin/controller-instance_linux_${TARGETARCH} /controller-instance
ENTRYPOINT ["/controller-instance"]
CMD ["help"]
