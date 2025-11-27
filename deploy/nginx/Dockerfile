FROM nginx:1.29.3-alpine3.22

USER root
RUN apk upgrade --no-cache && \
    rm -rf /var/cache/apk/* /tmp/*

COPY --chown=nginx:nginx ./deploy/nginx/nginx.conf /etc/nginx/nginx.conf

RUN mkdir -p /var/log/nginx /var/cache/nginx/client_temp && \
    chown -R nginx:nginx /var/log/nginx /var/cache/nginx && \
    chmod -R 755 /var/log/nginx /var/cache/nginx

USER nginx

HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO- http://localhost/health >/dev/null 2>&1 || exit 1

EXPOSE 80

STOPSIGNAL SIGTERM

CMD ["nginx", "-g", "daemon off;"]
