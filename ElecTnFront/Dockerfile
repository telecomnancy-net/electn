# syntax=docker/dockerfile:1
ARG NODE_VERSION=24
ARG PNPM_VERSION=10

FROM node:${NODE_VERSION}-alpine AS builder
ARG PNPM_VERSION

# pnpm is pinned explicitly: corepack is deprecated and no longer shipped with
# recent Node releases. The lockfile is version 9, which pnpm 10 reads as-is.
RUN npm install -g pnpm@${PNPM_VERSION}

WORKDIR /app
ENV CI=true

# Install dependencies first so the layer is reused when only sources change.
# The prepare script is allowed to fail here (sources are not copied yet).
COPY package.json pnpm-lock.yaml .npmrc ./
RUN --mount=type=cache,id=pnpm-store,target=/root/.local/share/pnpm/store \
	pnpm install --frozen-lockfile

COPY . .
RUN pnpm build

# The adapter-node output is self-contained (only node: builtins), so the
# runtime image needs neither node_modules nor the sources.
FROM node:${NODE_VERSION}-alpine AS runner

WORKDIR /app

# API_INTERNAL_URL and ORIGIN are read at runtime ($env/dynamic/private), so
# they are injected with `docker run -e` / the orchestrator, never baked in.
# 512K (the default) is too small for the 400 KB CSV and 256 KB logo uploads.
ENV NODE_ENV=production \
	PORT=3000 \
	HOST=0.0.0.0 \
	BODY_SIZE_LIMIT=1M

COPY --from=builder --chown=node:node /app/build ./build
COPY --from=builder --chown=node:node /app/package.json ./package.json

USER node

EXPOSE 3000

# Goes through the BFF proxy, so it also checks that the backend is reachable.
HEALTHCHECK --interval=15s --timeout=5s --start-period=20s --retries=5 \
	CMD wget -qO- "http://127.0.0.1:${PORT}/api/health" >/dev/null 2>&1 || exit 1

CMD ["node", "build"]
