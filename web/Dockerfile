FROM node:24-alpine AS builder
WORKDIR /web
ARG APP
RUN case "$APP" in account-platform|project-center) ;; *) exit 64 ;; esac
COPY ${APP}/package.json ${APP}/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY ${APP}/ ./
ARG BUILD_ENV=dev
ARG VITE_ACCOUNT_PLATFORM_URL
ARG VITE_GMT_URL
ARG VITE_OPS_URL
RUN npm run build -- --mode "$BUILD_ENV" && test -s dist/index.html && ls dist/assets/*.js >/dev/null

FROM nginx:alpine
ENV PLATFORM_UPSTREAM=http://platform-server:7000
COPY default.conf.template /etc/nginx/templates/default.conf.template
COPY --from=builder /web/dist/ /usr/share/nginx/html/
EXPOSE 80
