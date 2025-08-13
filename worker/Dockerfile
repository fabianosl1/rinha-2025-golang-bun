FROM oven/bun:latest AS builder

WORKDIR /app

COPY bun.lock package.json index.ts ./

COPY ./src ./src

RUN bun install

RUN bun build ./index.ts --compile --outfile worker

FROM oven/bun:slim

WORKDIR /app

COPY --from=builder /app/worker .

RUN chmod +x ./worker

CMD ["./worker"]
