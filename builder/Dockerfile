FROM ghcr.io/pnpm/pnpm:11 AS build

RUN pnpm runtime set node 24 -g

WORKDIR /app

COPY package.json pnpm-lock.yaml ./
RUN --mount=type=cache,id=pnpm,target=/pnpm/store \
    pnpm install --frozen-lockfile

COPY . .
RUN pnpm build

RUN groupadd -g 1000 builder; \
    useradd -m -u 1000 -s /bin/sh -g builder builder
USER builder

RUN mkdir -p /home/builder/.agents
COPY skills /home/builder/.agents/skills

CMD ["node", "dist/index.js"]
