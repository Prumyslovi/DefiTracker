FROM postgres:17-alpine

COPY database/init/ /docker-entrypoint-initdb.d/
