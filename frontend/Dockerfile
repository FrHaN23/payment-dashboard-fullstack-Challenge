# ---------- Build stage ----------
FROM node:20-slim AS builder

WORKDIR /app

RUN corepack enable && corepack prepare pnpm@latest --activate

COPY package.json pnpm-lock.yaml ./

RUN pnpm install --frozen-lockfile

COPY . .

RUN pnpm build

# ---------- Runtime stage ----------
FROM node:20-slim AS runner

WORKDIR /app

ENV NODE_ENV=production
ENV HOST=0.0.0.0
ENV PORT=3000

COPY --from=builder /app/.output ./.output

# Expose the port Nuxt runs on
EXPOSE 3000

# Start the server using the standalone Nitro server
CMD ["node", ".output/server/index.mjs"]