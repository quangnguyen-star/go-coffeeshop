# syntax=docker/dockerfile:1
# go-coffeeshop-dklm — Go service. Builds ./cmd/app when present, else the module root. Listens on $PORT.
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app \
    $( [ -d ./cmd/app ] && echo ./cmd/app || echo . )

FROM gcr.io/distroless/static-debian12:nonroot AS runtime
WORKDIR /app
ENV PORT=8080
COPY --from=build /out/app /app/app
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/app"]
