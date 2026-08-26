FROM ghcr.io/pnpm/pnpm:11 AS build

RUN pnpm runtime set node 24 -g

WORKDIR /app

COPY package.json pnpm-lock.yaml ./
RUN --mount=type=cache,id=pnpm,target=/pnpm/store \
    pnpm install --frozen-lockfile

COPY . .
RUN pnpm build

RUN mkdir -p /root/.agents
COPY skills /root/.agents/skills

CMD ["node", "dist/index.js"]
