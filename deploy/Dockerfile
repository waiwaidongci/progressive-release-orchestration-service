FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /released ./cmd/released
FROM gcr.io/distroless/static-debian12
COPY --from=build /released /released
EXPOSE 8088
ENTRYPOINT ["/released"]
