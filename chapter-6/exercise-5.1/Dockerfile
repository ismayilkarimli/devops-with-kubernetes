FROM --platform=$BUILDPLATFORM golang:1.27.3 AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY cmd/site/main.go .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /dummysite main.go

FROM build AS controller-build
ARG SITE_IMAGE
COPY go.mod go.sum ./
RUN go mod download
COPY dummysite.go .
RUN test -n "$SITE_IMAGE" && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X main.siteImage=$SITE_IMAGE" -o /controller dummysite.go

FROM scratch AS controller
COPY --from=controller-build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=controller-build /controller /controller
USER 65534:65534
ENTRYPOINT ["/controller"]

FROM scratch AS site
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /dummysite /dummysite
USER 65534:65534
ENTRYPOINT ["/dummysite"]
