FROM postgres:18.6-alpine

# Keep initialization independent of host bind-mount permissions.
# The official entrypoint sources non-executable .sh files.
COPY --chmod=0644 001_databases.sh /docker-entrypoint-initdb.d/001_databases.sh
