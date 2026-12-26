#!/usr/bin/env bash
# Enable extra drivers only in disposable verification copies.
set -euo pipefail
fixtures=$(realpath "$(dirname "$0")/testdata")
cd "${1:?expected scratch project}"
cp "$fixtures/mysql_test.go" database/migrations/
cp "$fixtures/testurl_test.go" server/
sed -i -e '/"go.laravel.com\/db\/sqlite"/a\	"go.laravel.com/db/postgres"\n	"go.laravel.com/db/mysql"' \
  -e 's/sqlite.Driver)/sqlite.Driver, postgres.Driver, mysql.Driver)/' server/database.go
GOWORK=off go mod edit -require=github.com/2013xile/dayeye/packages/sso@v0.1.0
GOWORK=off go mod tidy
