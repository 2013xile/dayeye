# 2026-12-25 依赖清单

Go 运行与测试模块、pnpm 锁定包（含其他平台可选工具）和 UI 源码。版本与完整性见 go.sum、pnpm-lock.yaml。分发程序时请附 LICENSE 和 NOTICES.txt。工具与浏览器不随二进制分发。

允许商用，分发须保留许可、版权和免责声明。Apache-2.0 另保留 NOTICE、标明修改，BSD 不借名背书。OFL 字体随软件附许可，不能单卖或擅用保留名。MPL 工具如另行分发须提供受覆盖文件源码及修改。CC BY 数据须署名、链接许可并标明修改，BlueOak 保留许可，Unlicense 见原文。

包 | 版本 | 来源 | 用途 | 许可
---|---|---|---|---
filippo.io/edwards25519 | v1.2.0 | https://pkg.go.dev/filippo.io/edwards25519@v1.2.0 | MySQL driver authentication | BSD-3-Clause
github.com/go-sql-driver/mysql | v1.10.1 | https://pkg.go.dev/github.com/go-sql-driver/mysql@v1.10.1 | MySQL connections | MPL-2.0
github.com/coreos/go-oidc/v3 | v3.22.0 | https://pkg.go.dev/github.com/coreos/go-oidc/v3@v3.22.0 | Issuer discovery and ID token verification | Apache-2.0
github.com/go-jose/go-jose/v4 | v4.1.8 | https://pkg.go.dev/github.com/go-jose/go-jose/v4@v4.1.8 | Signed identity tokens | Apache-2.0
golang.org/x/oauth2 | v0.38.0 | https://pkg.go.dev/golang.org/x/oauth2@v0.38.0 | OAuth code exchange and PKCE | BSD-3-Clause
shadcn/ui | new-york-v4 · 2026-12-24 | https://ui.shadcn.com/r/styles/new-york-v4/input.json | Input 和 Button 本地适配 | MIT
shadcn/ui | base-lyra · 2026-12-25 | https://ui.shadcn.com/r/styles/base-lyra/select.json | Select 本地适配（Base UI） | MIT
github.com/2013xile/dayeye/core | v0.1.0 | https://github.com/2013xile/dayeye/tree/main/core | Application configuration, storage, HTTP, sessions and CLI | Apache-2.0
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
@babel/code-frame | 7.29.20 | https://www.npmjs.com/package/@babel/code-frame/v/7.29.20 | 构建、浏览器测试或传递依赖 | MIT
@babel/compat-data | 7.29.17 | https://www.npmjs.com/package/@babel/compat-data/v/7.29.17 | 构建、浏览器测试或传递依赖 | MIT
@babel/core | 7.29.21 | https://www.npmjs.com/package/@babel/core/v/7.29.21 | 构建、浏览器测试或传递依赖 | MIT
@babel/generator | 7.29.21 | https://www.npmjs.com/package/@babel/generator/v/7.29.21 | 构建、浏览器测试或传递依赖 | MIT
@babel/helper-compilation-targets | 7.29.17 | https://www.npmjs.com/package/@babel/helper-compilation-targets/v/7.29.17 | 构建、浏览器测试或传递依赖 | MIT
@babel/helper-globals | 7.29.17 | https://www.npmjs.com/package/@babel/helper-globals/v/7.29.17 | 构建、浏览器测试或传递依赖 | MIT
@babel/helper-module-imports | 7.29.17 | https://www.npmjs.com/package/@babel/helper-module-imports/v/7.29.17 | 构建、浏览器测试或传递依赖 | MIT
@babel/helper-module-transforms | 7.29.20 | https://www.npmjs.com/package/@babel/helper-module-transforms/v/7.29.20 | 构建、浏览器测试或传递依赖 | MIT
@babel/helper-plugin-utils | 7.29.17 | https://www.npmjs.com/package/@babel/helper-plugin-utils/v/7.29.17 | 构建、浏览器测试或传递依赖 | MIT
@babel/helper-string-parser | 7.29.20 | https://www.npmjs.com/package/@babel/helper-string-parser/v/7.29.20 | 构建、浏览器测试或传递依赖 | MIT
@babel/helper-validator-identifier | 7.29.20 | https://www.npmjs.com/package/@babel/helper-validator-identifier/v/7.29.20 | 构建、浏览器测试或传递依赖 | MIT
@babel/helper-validator-option | 7.29.17 | https://www.npmjs.com/package/@babel/helper-validator-option/v/7.29.17 | 构建、浏览器测试或传递依赖 | MIT
@babel/helpers | 7.29.20 | https://www.npmjs.com/package/@babel/helpers/v/7.29.20 | 构建、浏览器测试或传递依赖 | MIT
@babel/parser | 7.29.21 | https://www.npmjs.com/package/@babel/parser/v/7.29.21 | 构建、浏览器测试或传递依赖 | MIT
@babel/plugin-transform-react-jsx-self | 7.29.7 | https://www.npmjs.com/package/@babel/plugin-transform-react-jsx-self/v/7.29.7 | 构建、浏览器测试或传递依赖 | MIT
@babel/plugin-transform-react-jsx-source | 7.29.7 | https://www.npmjs.com/package/@babel/plugin-transform-react-jsx-source/v/7.29.7 | 构建、浏览器测试或传递依赖 | MIT
@babel/runtime | 8.1.8 | https://www.npmjs.com/package/@babel/runtime/v/8.1.8 | 构建、浏览器测试或传递依赖 | MIT
@babel/template | 7.29.17 | https://www.npmjs.com/package/@babel/template/v/7.29.17 | 构建、浏览器测试或传递依赖 | MIT
@babel/traverse | 7.29.20 | https://www.npmjs.com/package/@babel/traverse/v/7.29.20 | 构建、浏览器测试或传递依赖 | MIT
@babel/types | 7.29.20 | https://www.npmjs.com/package/@babel/types/v/7.29.20 | 构建、浏览器测试或传递依赖 | MIT
@base-ui/react | 1.10.0 | https://www.npmjs.com/package/@base-ui/react/v/1.10.0 | 界面、交互或校验 | MIT
@base-ui/utils | 0.6.0 | https://www.npmjs.com/package/@base-ui/utils/v/0.6.0 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/aix-ppc64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/aix-ppc64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/android-arm64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/android-arm64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/android-arm | 0.28.2 | https://www.npmjs.com/package/@esbuild/android-arm/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/android-x64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/android-x64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/darwin-arm64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/darwin-arm64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/darwin-x64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/darwin-x64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/freebsd-arm64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/freebsd-arm64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/freebsd-x64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/freebsd-x64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/linux-arm64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/linux-arm64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/linux-arm | 0.28.2 | https://www.npmjs.com/package/@esbuild/linux-arm/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/linux-ia32 | 0.28.2 | https://www.npmjs.com/package/@esbuild/linux-ia32/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/linux-loong64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/linux-loong64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/linux-mips64el | 0.28.2 | https://www.npmjs.com/package/@esbuild/linux-mips64el/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/linux-ppc64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/linux-ppc64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/linux-riscv64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/linux-riscv64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/linux-s390x | 0.28.2 | https://www.npmjs.com/package/@esbuild/linux-s390x/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/linux-x64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/linux-x64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/netbsd-arm64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/netbsd-arm64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/netbsd-x64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/netbsd-x64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/openbsd-arm64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/openbsd-arm64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/openbsd-x64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/openbsd-x64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/openharmony-arm64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/openharmony-arm64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/sunos-x64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/sunos-x64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/win32-arm64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/win32-arm64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/win32-ia32 | 0.28.2 | https://www.npmjs.com/package/@esbuild/win32-ia32/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@esbuild/win32-x64 | 0.28.2 | https://www.npmjs.com/package/@esbuild/win32-x64/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
@floating-ui/core | 1.8.1 | https://www.npmjs.com/package/@floating-ui/core/v/1.8.1 | 构建、浏览器测试或传递依赖 | MIT
@floating-ui/dom | 1.8.1 | https://www.npmjs.com/package/@floating-ui/dom/v/1.8.1 | 构建、浏览器测试或传递依赖 | MIT
@floating-ui/react-dom | 2.1.10 | https://www.npmjs.com/package/@floating-ui/react-dom/v/2.1.10 | 构建、浏览器测试或传递依赖 | MIT
@floating-ui/utils | 0.2.13 | https://www.npmjs.com/package/@floating-ui/utils/v/0.2.13 | 构建、浏览器测试或传递依赖 | MIT
@fontsource-variable/geist-mono | 5.3.1 | https://www.npmjs.com/package/@fontsource-variable/geist-mono/v/5.3.1 | 界面、交互或校验 | OFL-1.1
@jridgewell/gen-mapping | 0.3.13 | https://www.npmjs.com/package/@jridgewell/gen-mapping/v/0.3.13 | 构建、浏览器测试或传递依赖 | MIT
@jridgewell/remapping | 2.3.5 | https://www.npmjs.com/package/@jridgewell/remapping/v/2.3.5 | 构建、浏览器测试或传递依赖 | MIT
@jridgewell/resolve-uri | 3.1.3 | https://www.npmjs.com/package/@jridgewell/resolve-uri/v/3.1.3 | 构建、浏览器测试或传递依赖 | MIT
@jridgewell/sourcemap-codec | 1.6.0 | https://www.npmjs.com/package/@jridgewell/sourcemap-codec/v/1.6.0 | 构建、浏览器测试或传递依赖 | MIT
@jridgewell/trace-mapping | 0.3.31 | https://www.npmjs.com/package/@jridgewell/trace-mapping/v/0.3.31 | 构建、浏览器测试或传递依赖 | MIT
@rolldown/pluginutils | 1.0.0-rc.3 | https://www.npmjs.com/package/@rolldown/pluginutils/v/1.0.0-rc.3 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-android-arm-eabi | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-android-arm-eabi/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-android-arm64 | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-android-arm64/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-android-x64 | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-android-x64/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-darwin-arm64 | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-darwin-arm64/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-darwin-x64 | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-darwin-x64/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-freebsd-arm64 | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-freebsd-arm64/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-freebsd-x64 | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-freebsd-x64/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-arm-gnueabihf | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-arm-gnueabihf/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-arm-musleabihf | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-arm-musleabihf/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-arm64-gnu | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-arm64-gnu/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-arm64-musl | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-arm64-musl/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-loong64-gnu | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-loong64-gnu/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-loong64-musl | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-loong64-musl/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-ppc64-gnu | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-ppc64-gnu/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-ppc64-musl | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-ppc64-musl/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-riscv64-gnu | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-riscv64-gnu/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-riscv64-musl | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-riscv64-musl/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-s390x-gnu | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-s390x-gnu/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-x64-gnu | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-x64-gnu/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-linux-x64-musl | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-linux-x64-musl/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-openbsd-x64 | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-openbsd-x64/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-openharmony-arm64 | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-openharmony-arm64/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-win32-arm64-msvc | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-win32-arm64-msvc/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-win32-ia32-msvc | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-win32-ia32-msvc/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-win32-x64-gnu | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-win32-x64-gnu/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@rollup/rollup-win32-x64-msvc | 4.71.1 | https://www.npmjs.com/package/@rollup/rollup-win32-x64-msvc/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/node | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/node/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide-android-arm64 | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide-android-arm64/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide-darwin-arm64 | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide-darwin-arm64/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide-darwin-x64 | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide-darwin-x64/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide-freebsd-x64 | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide-freebsd-x64/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide-linux-arm-gnueabihf | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide-linux-arm-gnueabihf/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide-linux-arm64-gnu | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide-linux-arm64-gnu/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide-linux-arm64-musl | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide-linux-arm64-musl/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide-linux-x64-gnu | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide-linux-x64-gnu/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide-linux-x64-musl | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide-linux-x64-musl/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide-wasm32-wasi | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide-wasm32-wasi/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide-win32-arm64-msvc | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide-win32-arm64-msvc/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide-win32-x64-msvc | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide-win32-x64-msvc/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/oxide | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/oxide/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tailwindcss/vite | 4.3.5 | https://www.npmjs.com/package/@tailwindcss/vite/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
@tanstack/history | 1.162.5 | https://www.npmjs.com/package/@tanstack/history/v/1.162.5 | 构建、浏览器测试或传递依赖 | MIT
@tanstack/query-core | 5.108.9 | https://www.npmjs.com/package/@tanstack/query-core/v/5.108.9 | 构建、浏览器测试或传递依赖 | MIT
@tanstack/react-query | 5.108.9 | https://www.npmjs.com/package/@tanstack/react-query/v/5.108.9 | 界面、交互或校验 | MIT
@tanstack/react-router | 1.172.0 | https://www.npmjs.com/package/@tanstack/react-router/v/1.172.0 | 界面、交互或校验 | MIT
@tanstack/react-store | 0.11.4 | https://www.npmjs.com/package/@tanstack/react-store/v/0.11.4 | 构建、浏览器测试或传递依赖 | MIT
@tanstack/react-table | 8.21.3 | https://www.npmjs.com/package/@tanstack/react-table/v/8.21.3 | 界面、交互或校验 | MIT
@tanstack/router-core | 1.173.0 | https://www.npmjs.com/package/@tanstack/router-core/v/1.173.0 | 构建、浏览器测试或传递依赖 | MIT
@tanstack/store | 0.11.3 | https://www.npmjs.com/package/@tanstack/store/v/0.11.3 | 构建、浏览器测试或传递依赖 | MIT
@tanstack/table-core | 8.21.3 | https://www.npmjs.com/package/@tanstack/table-core/v/8.21.3 | 构建、浏览器测试或传递依赖 | MIT
@types/babel__core | 7.20.5 | https://www.npmjs.com/package/@types/babel__core/v/7.20.5 | 构建、浏览器测试或传递依赖 | MIT
@types/babel__generator | 7.27.1 | https://www.npmjs.com/package/@types/babel__generator/v/7.27.1 | 构建、浏览器测试或传递依赖 | MIT
@types/babel__template | 7.4.4 | https://www.npmjs.com/package/@types/babel__template/v/7.4.4 | 构建、浏览器测试或传递依赖 | MIT
@types/babel__traverse | 7.28.0 | https://www.npmjs.com/package/@types/babel__traverse/v/7.28.0 | 构建、浏览器测试或传递依赖 | MIT
@types/estree | 1.0.11 | https://www.npmjs.com/package/@types/estree/v/1.0.11 | 构建、浏览器测试或传递依赖 | MIT
@types/node | 22.20.8 | https://www.npmjs.com/package/@types/node/v/22.20.8 | 构建、浏览器测试或传递依赖 | MIT
@types/react-dom | 19.3.0 | https://www.npmjs.com/package/@types/react-dom/v/19.3.0 | 构建、浏览器测试或传递依赖 | MIT
@types/react | 19.3.4 | https://www.npmjs.com/package/@types/react/v/19.3.4 | 构建、浏览器测试或传递依赖 | MIT
@vitejs/plugin-react | 5.2.0 | https://www.npmjs.com/package/@vitejs/plugin-react/v/5.2.0 | 构建、浏览器测试或传递依赖 | MIT
baseline-browser-mapping | 2.11.46 | https://www.npmjs.com/package/baseline-browser-mapping/v/2.11.46 | 构建、浏览器测试或传递依赖 | Apache-2.0
browserslist | 4.30.0 | https://www.npmjs.com/package/browserslist/v/4.30.0 | 构建、浏览器测试或传递依赖 | MIT
caniuse-lite | 1.0.30001835 | https://www.npmjs.com/package/caniuse-lite/v/1.0.30001835 | 构建、浏览器测试或传递依赖 | CC-BY-4.0
convert-source-map | 2.0.0 | https://www.npmjs.com/package/convert-source-map/v/2.0.0 | 构建、浏览器测试或传递依赖 | MIT
cookie-es | 3.1.1 | https://www.npmjs.com/package/cookie-es/v/3.1.1 | 构建、浏览器测试或传递依赖 | MIT
csstype | 3.2.4 | https://www.npmjs.com/package/csstype/v/3.2.4 | 构建、浏览器测试或传递依赖 | MIT
debug | 4.4.3 | https://www.npmjs.com/package/debug/v/4.4.3 | 构建、浏览器测试或传递依赖 | MIT
detect-libc | 2.1.2 | https://www.npmjs.com/package/detect-libc/v/2.1.2 | 构建、浏览器测试或传递依赖 | Apache-2.0
electron-to-chromium | 1.5.514 | https://www.npmjs.com/package/electron-to-chromium/v/1.5.514 | 构建、浏览器测试或传递依赖 | ISC
enhanced-resolve | 5.27.3 | https://www.npmjs.com/package/enhanced-resolve/v/5.27.3 | 构建、浏览器测试或传递依赖 | MIT
esbuild | 0.28.2 | https://www.npmjs.com/package/esbuild/v/0.28.2 | 构建、浏览器测试或传递依赖 | MIT
escalade | 3.2.0 | https://www.npmjs.com/package/escalade/v/3.2.0 | 构建、浏览器测试或传递依赖 | MIT
fdir | 6.5.0 | https://www.npmjs.com/package/fdir/v/6.5.0 | 构建、浏览器测试或传递依赖 | MIT
fsevents | 2.3.3 | https://www.npmjs.com/package/fsevents/v/2.3.3 | 构建、浏览器测试或传递依赖 | MIT
gensync | 1.0.0-beta.2 | https://www.npmjs.com/package/gensync/v/1.0.0-beta.2 | 构建、浏览器测试或传递依赖 | MIT
graceful-fs | 4.2.12 | https://www.npmjs.com/package/graceful-fs/v/4.2.12 | 构建、浏览器测试或传递依赖 | BlueOak-1.0.0
isbot | 5.2.6 | https://www.npmjs.com/package/isbot/v/5.2.6 | 构建、浏览器测试或传递依赖 | Unlicense
jiti | 2.7.0 | https://www.npmjs.com/package/jiti/v/2.7.0 | 构建、浏览器测试或传递依赖 | MIT
js-tokens | 4.0.0 | https://www.npmjs.com/package/js-tokens/v/4.0.0 | 构建、浏览器测试或传递依赖 | MIT
jsesc | 3.1.0 | https://www.npmjs.com/package/jsesc/v/3.1.0 | 构建、浏览器测试或传递依赖 | MIT
json5 | 2.2.3 | https://www.npmjs.com/package/json5/v/2.2.3 | 构建、浏览器测试或传递依赖 | MIT
lightningcss-android-arm64 | 1.33.0 | https://www.npmjs.com/package/lightningcss-android-arm64/v/1.33.0 | 构建、浏览器测试或传递依赖 | MPL-2.0
lightningcss-darwin-arm64 | 1.33.0 | https://www.npmjs.com/package/lightningcss-darwin-arm64/v/1.33.0 | 构建、浏览器测试或传递依赖 | MPL-2.0
lightningcss-darwin-x64 | 1.33.0 | https://www.npmjs.com/package/lightningcss-darwin-x64/v/1.33.0 | 构建、浏览器测试或传递依赖 | MPL-2.0
lightningcss-freebsd-x64 | 1.33.0 | https://www.npmjs.com/package/lightningcss-freebsd-x64/v/1.33.0 | 构建、浏览器测试或传递依赖 | MPL-2.0
lightningcss-linux-arm-gnueabihf | 1.33.0 | https://www.npmjs.com/package/lightningcss-linux-arm-gnueabihf/v/1.33.0 | 构建、浏览器测试或传递依赖 | MPL-2.0
lightningcss-linux-arm64-gnu | 1.33.0 | https://www.npmjs.com/package/lightningcss-linux-arm64-gnu/v/1.33.0 | 构建、浏览器测试或传递依赖 | MPL-2.0
lightningcss-linux-arm64-musl | 1.33.0 | https://www.npmjs.com/package/lightningcss-linux-arm64-musl/v/1.33.0 | 构建、浏览器测试或传递依赖 | MPL-2.0
lightningcss-linux-x64-gnu | 1.33.0 | https://www.npmjs.com/package/lightningcss-linux-x64-gnu/v/1.33.0 | 构建、浏览器测试或传递依赖 | MPL-2.0
lightningcss-linux-x64-musl | 1.33.0 | https://www.npmjs.com/package/lightningcss-linux-x64-musl/v/1.33.0 | 构建、浏览器测试或传递依赖 | MPL-2.0
lightningcss-win32-arm64-msvc | 1.33.0 | https://www.npmjs.com/package/lightningcss-win32-arm64-msvc/v/1.33.0 | 构建、浏览器测试或传递依赖 | MPL-2.0
lightningcss-win32-x64-msvc | 1.33.0 | https://www.npmjs.com/package/lightningcss-win32-x64-msvc/v/1.33.0 | 构建、浏览器测试或传递依赖 | MPL-2.0
lightningcss | 1.33.0 | https://www.npmjs.com/package/lightningcss/v/1.33.0 | 构建、浏览器测试或传递依赖 | MPL-2.0
lru-cache | 5.1.1 | https://www.npmjs.com/package/lru-cache/v/5.1.1 | 构建、浏览器测试或传递依赖 | ISC
lucide-react | 1.96.0 | https://www.npmjs.com/package/lucide-react/v/1.96.0 | 界面、交互或校验 | ISC
magic-string | 1.5.3 | https://www.npmjs.com/package/magic-string/v/1.5.3 | 构建、浏览器测试或传递依赖 | MIT
ms | 2.1.3 | https://www.npmjs.com/package/ms/v/2.1.3 | 构建、浏览器测试或传递依赖 | MIT
nanoid | 3.3.20 | https://www.npmjs.com/package/nanoid/v/3.3.20 | 构建、浏览器测试或传递依赖 | MIT
node-releases | 2.0.70 | https://www.npmjs.com/package/node-releases/v/2.0.70 | 构建、浏览器测试或传递依赖 | MIT
picocolors | 1.1.1 | https://www.npmjs.com/package/picocolors/v/1.1.1 | 构建、浏览器测试或传递依赖 | ISC
picomatch | 4.0.7 | https://www.npmjs.com/package/picomatch/v/4.0.7 | 构建、浏览器测试或传递依赖 | MIT
playwright-core | 1.66.1 | https://www.npmjs.com/package/playwright-core/v/1.66.1 | 构建、浏览器测试或传递依赖 | Apache-2.0
playwright | 1.66.1 | https://www.npmjs.com/package/playwright/v/1.66.1 | 构建、浏览器测试或传递依赖 | Apache-2.0
postcss | 8.5.35 | https://www.npmjs.com/package/postcss/v/8.5.35 | 构建、浏览器测试或传递依赖 | MIT
prettier | 3.10.3 | https://www.npmjs.com/package/prettier/v/3.10.3 | 构建、浏览器测试或传递依赖 | MIT
react-dom | 19.3.1 | https://www.npmjs.com/package/react-dom/v/19.3.1 | 界面、交互或校验 | MIT
react-hook-form | 7.94.0 | https://www.npmjs.com/package/react-hook-form/v/7.94.0 | 界面、交互或校验 | MIT
react-refresh | 0.18.0 | https://www.npmjs.com/package/react-refresh/v/0.18.0 | 构建、浏览器测试或传递依赖 | MIT
react | 19.3.1 | https://www.npmjs.com/package/react/v/19.3.1 | 界面、交互或校验 | MIT
reselect | 5.4.0 | https://www.npmjs.com/package/reselect/v/5.4.0 | 构建、浏览器测试或传递依赖 | MIT
rollup | 4.71.1 | https://www.npmjs.com/package/rollup/v/4.71.1 | 构建、浏览器测试或传递依赖 | MIT
scheduler | 0.28.0 | https://www.npmjs.com/package/scheduler/v/0.28.0 | 构建、浏览器测试或传递依赖 | MIT
semver | 6.3.2 | https://www.npmjs.com/package/semver/v/6.3.2 | 构建、浏览器测试或传递依赖 | ISC
seroval-plugins | 1.9.1 | https://www.npmjs.com/package/seroval-plugins/v/1.9.1 | 构建、浏览器测试或传递依赖 | MIT
seroval | 1.9.5 | https://www.npmjs.com/package/seroval/v/1.9.5 | 构建、浏览器测试或传递依赖 | MIT
source-map-js | 1.3.0 | https://www.npmjs.com/package/source-map-js/v/1.3.0 | 构建、浏览器测试或传递依赖 | BSD-3-Clause
tailwindcss | 4.3.5 | https://www.npmjs.com/package/tailwindcss/v/4.3.5 | 构建、浏览器测试或传递依赖 | MIT
tapable | 2.3.6 | https://www.npmjs.com/package/tapable/v/2.3.6 | 构建、浏览器测试或传递依赖 | MIT
tinyglobby | 0.2.17 | https://www.npmjs.com/package/tinyglobby/v/0.2.17 | 构建、浏览器测试或传递依赖 | MIT
typescript | 5.9.3 | https://www.npmjs.com/package/typescript/v/5.9.3 | 构建、浏览器测试或传递依赖 | Apache-2.0
undici-types | 6.21.0 | https://www.npmjs.com/package/undici-types/v/6.21.0 | 构建、浏览器测试或传递依赖 | MIT
update-browserslist-db | 1.4.0 | https://www.npmjs.com/package/update-browserslist-db/v/1.4.0 | 构建、浏览器测试或传递依赖 | MIT
use-sync-external-store | 1.7.0 | https://www.npmjs.com/package/use-sync-external-store/v/1.7.0 | 构建、浏览器测试或传递依赖 | MIT
vite | 7.3.8 | https://www.npmjs.com/package/vite/v/7.3.8 | 构建、浏览器测试或传递依赖 | MIT
yallist | 3.1.1 | https://www.npmjs.com/package/yallist/v/3.1.1 | 构建、浏览器测试或传递依赖 | ISC
zod | 4.6.7 | https://www.npmjs.com/package/zod/v/4.6.7 | 界面、交互或校验 | MIT

The unmodified MPL-2.0 MySQL driver source is available at https://github.com/go-sql-driver/mysql/tree/v1.10.1. Inform recipients of this source location and make any covered modifications available under MPL-2.0.
