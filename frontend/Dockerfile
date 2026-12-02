# syntax=docker/dockerfile:1

# Build-time settings (Next.js bakes them into the build):
#   API_BASE_URL                           where the Next server reaches the Go API, e.g. http://api:8080 on a private
#                                          network; used by the /api/v1 rewrite (fixed at build) and by server
#                                          components (read again at runtime, so pass it to the container too)
#   NEXT_PUBLIC_SITE_URL                   public URL of the site (canonical / hreflang links), e.g. https://didau.vn
#   NEXT_PUBLIC_GOOGLE_MAPS_EMBED_API_KEY  browser key restricted to the Maps Embed API + your domain (public by design)

FROM node:22-alpine AS base
ENV PNPM_HOME=/pnpm PATH=/pnpm:$PATH NEXT_TELEMETRY_DISABLED=1 COREPACK_ENABLE_DOWNLOAD_PROMPT=0
RUN corepack enable
WORKDIR /app

FROM base AS deps
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN --mount=type=cache,id=pnpm,target=/pnpm/store pnpm install --frozen-lockfile

FROM base AS build
ARG API_BASE_URL=http://api:8080
ARG NEXT_PUBLIC_SITE_URL=http://localhost:3000
ARG NEXT_PUBLIC_GOOGLE_MAPS_EMBED_API_KEY=
ENV API_BASE_URL=$API_BASE_URL \
    NEXT_PUBLIC_SITE_URL=$NEXT_PUBLIC_SITE_URL \
    NEXT_PUBLIC_GOOGLE_MAPS_EMBED_API_KEY=$NEXT_PUBLIC_GOOGLE_MAPS_EMBED_API_KEY
COPY --from=deps /app/node_modules ./node_modules
COPY . .
# Fonts come from Google Fonts at build time (next/font), so the build needs internet access; the API does not.
RUN pnpm build

FROM node:22-alpine AS runtime
WORKDIR /app
ARG API_BASE_URL=http://api:8080
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 PORT=3000 HOSTNAME=0.0.0.0 API_BASE_URL=$API_BASE_URL
RUN adduser -D -H -u 10001 app
COPY --from=build --chown=app /app/.next/standalone ./
COPY --from=build --chown=app /app/.next/static ./.next/static
COPY --from=build --chown=app /app/public ./public
USER app
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=3s --start-period=20s --retries=3 \
    CMD wget -qO- "http://127.0.0.1:${PORT}/favicon.ico" >/dev/null || exit 1
CMD ["node", "server.js"]
