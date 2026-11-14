FROM ghcr.io/pnpm/pnpm:11 AS base

RUN pnpm runtime set node 24 -g

FROM base AS deps

WORKDIR /app

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN --mount=type=cache,id=pnpm,target=/pnpm/store \
	pnpm install --prod --frozen-lockfile

FROM base AS build

WORKDIR /app

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN --mount=type=cache,id=pnpm,target=/pnpm/store \
	pnpm install --frozen-lockfile

COPY . .
RUN pnpm build

FROM base

# Setup sources.
RUN cat /etc/apt/sources.list.d/debian.sources \
		| sed 's/deb.debian.org/mirrors.tuna.tsinghua.edu.cn/' \
		> /etc/apt/sources.list.d/debian.sources.new \
	; \
	mv /etc/apt/sources.list.d/debian.sources.new /etc/apt/sources.list.d/debian.sources

# Install dependencies.
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
	--mount=type=cache,target=/var/lib/apt,sharing=locked \
	apt-get update; \
	apt-get install -y --no-install-recommends \
		git \
		ripgrep

# Setup user and group.
RUN groupadd -g 1000 builder; \
	useradd -m -u 1000 -s /bin/sh -g builder builder
USER builder

# Setup skills.
RUN mkdir -p /home/builder/.agents
COPY skills /home/builder/.agents/skills

# Setup application.
WORKDIR /app
COPY --from=deps /app/node_modules /app/node_modules
COPY --from=build /app/dist /app/dist

CMD ["node", "dist/index.js"]
