FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/cloudtask ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/cloudtask /cloudtask
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/cloudtask"]
