# Image of the Next.js site. Built by GitHub Actions; on the server it only runs.

# ---- 1. Dependencies (reused while package-lock.json does not change) ----
FROM node:22-alpine AS deps
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci

# ---- 2. Build ----
FROM node:22-alpine AS build
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY . .
# NEXT_PUBLIC_* values are written into the pages at build time, so they are
# build arguments (not secrets: they are visible in every page anyway).
ARG NEXT_PUBLIC_GA_ID=""
ARG NEXT_PUBLIC_SITE_URL=""
ENV NEXT_PUBLIC_GA_ID=$NEXT_PUBLIC_GA_ID \
    NEXT_PUBLIC_SITE_URL=$NEXT_PUBLIC_SITE_URL \
    API_INTERNAL_URL=http://kea-api:8081 \
    NEXT_TELEMETRY_DISABLED=1
RUN npm run build

# ---- 3. Run: only the standalone server, as the non-root "node" user ----
FROM node:22-alpine AS run
WORKDIR /app
ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    PORT=3000 \
    HOSTNAME=0.0.0.0 \
    API_INTERNAL_URL=http://kea-api:8081
COPY --from=build --chown=node:node /app/.next/standalone ./
COPY --from=build --chown=node:node /app/.next/static ./.next/static
COPY --from=build --chown=node:node /app/public ./public
USER node
EXPOSE 3000
CMD ["node", "server.js"]
