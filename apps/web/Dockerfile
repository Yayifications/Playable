FROM node:22-alpine AS dependencies
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci

FROM node:22-alpine AS build
WORKDIR /app
COPY --from=dependencies /app/node_modules ./node_modules
COPY . .
RUN npm run build

FROM node:22-alpine AS runtime
WORKDIR /app
ENV NODE_ENV=production
RUN addgroup -S playable && adduser -S playable -G playable
COPY --from=build --chown=playable:playable /app/.next/standalone ./
COPY --from=build --chown=playable:playable /app/.next/static ./.next/static
COPY --from=build --chown=playable:playable /app/public ./public
USER playable
EXPOSE 3000
ENV PORT=3000
ENV HOSTNAME=0.0.0.0
CMD ["node", "server.js"]

