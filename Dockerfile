# Two-stage build: compile in a full Go image, then copy only the binary into
# a minimal runtime image. The final image has no shell or package manager,
# which keeps it small (~15 MB) and reduces what an attacker could use.

# ---- Stage 1: build ---------------------------------------------------------
FROM golang:1.27-alpine AS build

WORKDIR /src

# Download dependencies first, in their own layer. Docker reuses this layer
# until go.mod/go.sum change, so ordinary code edits rebuild much faster.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0  -> fully static binary, no C libraries needed at runtime.
# -trimpath      -> strips local file paths from the binary.
# -ldflags=-s -w -> drops symbol/debug tables (~30% smaller). Stack traces in
#                   panics still show function names and line numbers.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/school ./cmd/school

# ---- Stage 2: run -----------------------------------------------------------
# distroless/static contains only CA certificates, timezone data, and a
# non-root user. "nonroot" runs the app without root privileges.
FROM gcr.io/distroless/static:nonroot

COPY --from=build /out/school /school

EXPOSE 8080
ENTRYPOINT ["/school"]
