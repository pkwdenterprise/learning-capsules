FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /capsules .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/* \
 && useradd --uid 10001 capsules && mkdir /data && chown capsules /data
COPY --from=build /capsules /capsules
ENV DATA_DIR=/data
USER capsules
VOLUME /data
EXPOSE 8080
CMD ["/capsules"]
