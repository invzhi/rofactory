FROM ghcr.io/pnpm/pnpm:11 AS build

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
		ripgrep

# Setup node application.
RUN pnpm runtime set node 24 -g

WORKDIR /app

COPY package.json pnpm-lock.yaml ./
RUN --mount=type=cache,id=pnpm,target=/pnpm/store \
    pnpm install --frozen-lockfile

COPY . .
RUN pnpm build

# Setup skills.
RUN mkdir -p /home/builder/.agents
COPY skills /home/builder/.agents/skills

# Setup user and group.
RUN groupadd -g 1000 builder; \
    useradd -m -u 1000 -s /bin/sh -g builder builder
USER builder

CMD ["node", "dist/index.js"]
