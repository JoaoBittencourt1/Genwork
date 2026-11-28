# The public gateway with the built web app (rule 65): Node runs only in the build stage, never in production.
# Build context is the repository root. The build stage runs on the build machine's platform, since the bundle is
# the same for every architecture.
FROM --platform=$BUILDPLATFORM node:26-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web ./
RUN npm run build

# nginx serves the web app and routes the APIs. deploy/nginx-gateway.conf.template is rendered by the image's
# entrypoint (envsubst, limited to the *_UPSTREAM variables and GATEWAY_PORT) into /etc/nginx/conf.d at every start.
# $$ is Dockerfile's escape for a literal $, so the filter anchors survive the build.
FROM nginx:stable-alpine
RUN rm -f /etc/nginx/conf.d/default.conf
ENV NGINX_ENVSUBST_FILTER="_UPSTREAM$$|^GATEWAY_PORT$$"
COPY --from=web /src/web/dist /srv/web
