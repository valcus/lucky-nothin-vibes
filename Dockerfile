# Stage 1: Build client
FROM node:20-alpine AS client-build
WORKDIR /app/client
COPY client/package.json client/package-lock.json ./
RUN npm ci
COPY client/ ./
RUN npm run build

# Stage 2: Build server
FROM golang:1.24-alpine AS server-build
WORKDIR /app/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -o lucky-vibes

# Stage 3: Final image
FROM alpine:3.21
WORKDIR /app/server
COPY --from=server-build /app/server/lucky-vibes ./lucky-vibes
COPY --from=client-build /app/client/dist /app/client/dist
EXPOSE 8080
CMD ["./lucky-vibes"]
