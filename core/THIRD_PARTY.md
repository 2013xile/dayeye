# Dayeye Core dependencies

This inventory covers the Go 1.27.5 runtime and all direct and indirect requirements in go.mod, including platform-specific packages. See go.sum for module checksums.

These licenses allow commercial redistribution. Distribute LICENSE and NOTICES.txt with the software. Retain copyright, license and disclaimer text, preserve applicable Apache notices and mark modified Apache files. Do not claim endorsement by BSD contributors. Bundled components retain the terms reproduced in NOTICES.txt.

Module | Version | Source | Use | License
---|---|---|---|---
filippo.io/edwards25519 | v1.2.0 | https://pkg.go.dev/filippo.io/edwards25519@v1.2.0 | MySQL driver authentication | BSD-3-Clause
github.com/go-sql-driver/mysql | v1.10.1 | https://pkg.go.dev/github.com/go-sql-driver/mysql@v1.10.1 | MySQL connections | MPL-2.0
github.com/coreos/go-oidc/v3 | v3.22.0 | https://pkg.go.dev/github.com/coreos/go-oidc/v3@v3.22.0 | Issuer discovery and ID token verification | Apache-2.0
github.com/go-jose/go-jose/v4 | v4.1.8 | https://pkg.go.dev/github.com/go-jose/go-jose/v4@v4.1.8 | Signed identity tokens | Apache-2.0
golang.org/x/oauth2 | v0.38.0 | https://pkg.go.dev/golang.org/x/oauth2@v0.38.0 | OAuth code exchange and PKCE | BSD-3-Clause
Go | 1.27.5 | https://go.dev/dl/ | Runtime and standard library | BSD-3-Clause
github.com/alexedwards/scs/v2 | v2.9.0 | https://pkg.go.dev/github.com/alexedwards/scs/v2@v2.9.0 | Session manager and store interfaces | MIT
github.com/cespare/xxhash/v2 | v2.3.0 | https://pkg.go.dev/github.com/cespare/xxhash/v2@v2.3.0 | Database and driver support | MIT
github.com/danielgtaylor/huma/v2 | v2.41.0 | https://pkg.go.dev/github.com/danielgtaylor/huma/v2@v2.41.0 | Typed HTTP endpoints and OpenAPI 3.1 | MIT
github.com/dustin/go-humanize | v1.1.0 | https://pkg.go.dev/github.com/dustin/go-humanize@v1.1.0 | Database and driver support | MIT
github.com/gertd/go-pluralize | v0.2.1 | https://pkg.go.dev/github.com/gertd/go-pluralize@v0.2.1 | Database and driver support | MIT
github.com/go-chi/chi/v5 | v5.5.0 | https://pkg.go.dev/github.com/go-chi/chi/v5@v5.5.0 | HTTP routing | MIT
github.com/go-viper/mapstructure/v2 | v2.4.0 | https://pkg.go.dev/github.com/go-viper/mapstructure/v2@v2.4.0 | Typed configuration decoding | MIT
github.com/google/uuid | v1.6.0 | https://pkg.go.dev/github.com/google/uuid@v1.6.0 | Database and driver support | BSD-3-Clause
github.com/inconshreveable/mousetrap | v1.1.0 | https://pkg.go.dev/github.com/inconshreveable/mousetrap@v1.1.0 | Windows console detection | Apache-2.0
github.com/jackc/pgpassfile | v1.0.0 | https://pkg.go.dev/github.com/jackc/pgpassfile@v1.0.0 | PostgreSQL driver and connection support | MIT
github.com/jackc/pgservicefile | v0.0.0-20240606120523-5a60cdf6a761 | https://pkg.go.dev/github.com/jackc/pgservicefile@v0.0.0-20240606120523-5a60cdf6a761 | PostgreSQL driver and connection support | MIT
github.com/jackc/pgx/v5 | v5.12.0 | https://pkg.go.dev/github.com/jackc/pgx/v5@v5.12.0 | PostgreSQL driver and connection support | MIT
github.com/jackc/puddle/v2 | v2.2.3 | https://pkg.go.dev/github.com/jackc/puddle/v2@v2.2.3 | PostgreSQL driver and connection support | MIT
github.com/joho/godotenv | v1.5.1 | https://pkg.go.dev/github.com/joho/godotenv@v1.5.1 | Dotenv parsing | MIT
github.com/knadh/koanf/maps | v0.1.2 | https://pkg.go.dev/github.com/knadh/koanf/maps@v0.1.2 | Layered configuration and file parsing | MIT
github.com/knadh/koanf/parsers/toml | v0.1.0 | https://pkg.go.dev/github.com/knadh/koanf/parsers/toml@v0.1.0 | Layered configuration and file parsing | MIT
github.com/knadh/koanf/parsers/yaml | v1.1.1 | https://pkg.go.dev/github.com/knadh/koanf/parsers/yaml@v1.1.1 | Layered configuration and file parsing | MIT
github.com/knadh/koanf/providers/rawbytes | v1.0.1 | https://pkg.go.dev/github.com/knadh/koanf/providers/rawbytes@v1.0.1 | Layered configuration and file parsing | MIT
github.com/knadh/koanf/v2 | v2.4.1 | https://pkg.go.dev/github.com/knadh/koanf/v2@v2.4.1 | Layered configuration and file parsing | MIT
github.com/mattn/go-isatty | v0.0.24 | https://pkg.go.dev/github.com/mattn/go-isatty@v0.0.24 | Database and driver support | MIT
github.com/mitchellh/copystructure | v1.2.0 | https://pkg.go.dev/github.com/mitchellh/copystructure@v1.2.0 | Configuration value copying | MIT
github.com/mitchellh/reflectwalk | v1.0.2 | https://pkg.go.dev/github.com/mitchellh/reflectwalk@v1.0.2 | Configuration value copying | MIT
github.com/ncruces/go-strftime | v1.1.0 | https://pkg.go.dev/github.com/ncruces/go-strftime@v1.1.0 | Database and driver support | MIT
github.com/pelletier/go-toml | v1.9.5 | https://pkg.go.dev/github.com/pelletier/go-toml@v1.9.5 | TOML decoding | MIT and Apache-2.0
github.com/remyoudompheng/bigfft | v0.0.0-20230129092748-24d4a6f8daec | https://pkg.go.dev/github.com/remyoudompheng/bigfft@v0.0.0-20230129092748-24d4a6f8daec | Database and driver support | BSD-3-Clause
github.com/spf13/cobra | v1.10.2 | https://pkg.go.dev/github.com/spf13/cobra@v1.10.2 | Command tree, help and completion | Apache-2.0
github.com/spf13/pflag | v1.1.0 | https://pkg.go.dev/github.com/spf13/pflag@v1.1.0 | Typed command flags | BSD-3-Clause
go.laravel.com | v0.5.0 | https://pkg.go.dev/go.laravel.com@v0.5.0 | Database pools, drivers and migrations | MIT
go.opentelemetry.io/otel | v1.47.0 | https://pkg.go.dev/go.opentelemetry.io/otel@v1.47.0 | Database tracing interfaces | Apache-2.0
go.opentelemetry.io/otel/trace | v1.47.0 | https://pkg.go.dev/go.opentelemetry.io/otel/trace@v1.47.0 | Database tracing interfaces | Apache-2.0
go.yaml.in/yaml/v3 | v3.0.6 | https://pkg.go.dev/go.yaml.in/yaml/v3@v3.0.6 | YAML decoding | MIT and Apache-2.0
golang.org/x/crypto | v0.59.0 | https://pkg.go.dev/golang.org/x/crypto@v0.59.0 | bcrypt and driver cryptography | BSD-3-Clause
golang.org/x/sync | v0.25.0 | https://pkg.go.dev/golang.org/x/sync@v0.25.0 | Connection pool synchronization | BSD-3-Clause
golang.org/x/sys | v0.50.0 | https://pkg.go.dev/golang.org/x/sys@v0.50.0 | Operating system interfaces | BSD-3-Clause
golang.org/x/text | v0.44.0 | https://pkg.go.dev/golang.org/x/text@v0.44.0 | Text processing | BSD-3-Clause
modernc.org/libc | v1.80.1 | https://pkg.go.dev/modernc.org/libc@v1.80.1 | Pure Go SQLite driver and runtime | BSD-3-Clause
modernc.org/mathutil | v1.7.1 | https://pkg.go.dev/modernc.org/mathutil@v1.7.1 | Pure Go SQLite driver and runtime | BSD-3-Clause
modernc.org/memory | v1.12.1 | https://pkg.go.dev/modernc.org/memory@v1.12.1 | Pure Go SQLite driver and runtime | BSD-3-Clause
modernc.org/sqlite | v1.62.0 | https://pkg.go.dev/modernc.org/sqlite@v1.62.0 | Pure Go SQLite driver and runtime | BSD-3-Clause

The unmodified MPL-2.0 MySQL driver source is available at https://github.com/go-sql-driver/mysql/tree/v1.10.1. Inform recipients of this source location and make any covered modifications available under MPL-2.0.
