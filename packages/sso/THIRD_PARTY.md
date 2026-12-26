# Dayeye SSO dependencies

This inventory covers the Go 1.27.5 runtime and all direct and indirect requirements in go.mod, including SQLite for migration tests. See go.sum for module checksums.

These licenses allow commercial redistribution. Distribute LICENSE and NOTICES.txt with the software. Retain copyright, license and disclaimer text, preserve applicable Apache notices and mark modified Apache files. Do not claim endorsement by BSD contributors. Bundled components retain the terms reproduced in NOTICES.txt.

Module | Version | Source | Use | License
---|---|---|---|---
Go | 1.27.5 | https://go.dev/dl/ | Runtime and standard library | BSD-3-Clause
github.com/coreos/go-oidc/v3 | v3.22.0 | https://pkg.go.dev/github.com/coreos/go-oidc/v3@v3.22.0 | Issuer discovery and ID token verification | Apache-2.0
github.com/go-jose/go-jose/v4 | v4.1.8 | https://pkg.go.dev/github.com/go-jose/go-jose/v4@v4.1.8 | Signed identity tokens | Apache-2.0
go.laravel.com | v0.5.0 | https://pkg.go.dev/go.laravel.com@v0.5.0 | Identity table migration and database tests | MIT
golang.org/x/oauth2 | v0.38.0 | https://pkg.go.dev/golang.org/x/oauth2@v0.38.0 | OAuth code exchange and PKCE | BSD-3-Clause
github.com/cespare/xxhash/v2 | v2.3.0 | https://pkg.go.dev/github.com/cespare/xxhash/v2@v2.3.0 | Database and driver support | MIT
github.com/dustin/go-humanize | v1.1.0 | https://pkg.go.dev/github.com/dustin/go-humanize@v1.1.0 | Database and driver support | MIT
github.com/gertd/go-pluralize | v0.2.1 | https://pkg.go.dev/github.com/gertd/go-pluralize@v0.2.1 | Database and driver support | MIT
github.com/google/uuid | v1.6.0 | https://pkg.go.dev/github.com/google/uuid@v1.6.0 | Database and driver support | BSD-3-Clause
github.com/joho/godotenv | v1.5.1 | https://pkg.go.dev/github.com/joho/godotenv@v1.5.1 | Dotenv parsing | MIT
github.com/mattn/go-isatty | v0.0.24 | https://pkg.go.dev/github.com/mattn/go-isatty@v0.0.24 | Database and driver support | MIT
github.com/ncruces/go-strftime | v1.1.0 | https://pkg.go.dev/github.com/ncruces/go-strftime@v1.1.0 | Database and driver support | MIT
github.com/remyoudompheng/bigfft | v0.0.0-20230129092748-24d4a6f8daec | https://pkg.go.dev/github.com/remyoudompheng/bigfft@v0.0.0-20230129092748-24d4a6f8daec | Database and driver support | BSD-3-Clause
go.opentelemetry.io/otel | v1.47.0 | https://pkg.go.dev/go.opentelemetry.io/otel@v1.47.0 | Database tracing interfaces | Apache-2.0
go.opentelemetry.io/otel/trace | v1.47.0 | https://pkg.go.dev/go.opentelemetry.io/otel/trace@v1.47.0 | Database tracing interfaces | Apache-2.0
go.yaml.in/yaml/v3 | v3.0.6 | https://pkg.go.dev/go.yaml.in/yaml/v3@v3.0.6 | YAML decoding | MIT and Apache-2.0
golang.org/x/crypto | v0.59.0 | https://pkg.go.dev/golang.org/x/crypto@v0.59.0 | Token verification support | BSD-3-Clause
golang.org/x/net | v0.63.0 | https://pkg.go.dev/golang.org/x/net@v0.63.0 | OAuth and HTTP support | BSD-3-Clause
golang.org/x/sys | v0.50.0 | https://pkg.go.dev/golang.org/x/sys@v0.50.0 | Operating system interfaces | BSD-3-Clause
modernc.org/libc | v1.80.1 | https://pkg.go.dev/modernc.org/libc@v1.80.1 | Pure Go SQLite driver and runtime | BSD-3-Clause
modernc.org/mathutil | v1.7.1 | https://pkg.go.dev/modernc.org/mathutil@v1.7.1 | Pure Go SQLite driver and runtime | BSD-3-Clause
modernc.org/memory | v1.12.1 | https://pkg.go.dev/modernc.org/memory@v1.12.1 | Pure Go SQLite driver and runtime | BSD-3-Clause
modernc.org/sqlite | v1.62.0 | https://pkg.go.dev/modernc.org/sqlite@v1.62.0 | Pure Go SQLite driver and runtime | BSD-3-Clause
