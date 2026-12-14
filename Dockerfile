# air's image, which App Platform builds from master (DECISIONS.md, R15). README.md lists
# the settings a deploy gives it.
FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /air ./cmd/air

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /air /air
USER 65532:65532
ENV AIR_ADDRESS=:8080
EXPOSE 8080
ENTRYPOINT ["/air"]
