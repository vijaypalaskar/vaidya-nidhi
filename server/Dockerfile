FROM golang:1.27-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY . .
RUN go mod tidy && go mod download
RUN go vet ./...
RUN go test ./...
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/vaidya-api .
RUN mkdir -p /out/uploads && chmod 750 /out/uploads

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/vaidya-api /app/vaidya-api
COPY --chown=65532:65532 --from=build /out/uploads /app/uploads
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/vaidya-api"]
