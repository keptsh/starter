# syntax=docker/dockerfile:1
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/kept-starter .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/kept-starter /kept-starter
WORKDIR /work
USER nonroot:nonroot
ENTRYPOINT ["/kept-starter"]
CMD ["list"]
