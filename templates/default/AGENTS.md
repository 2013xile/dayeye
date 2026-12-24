# 应用事实

见 README.md 的开发、构建、验证步骤。main.go 负责配置与嵌入，server/ 为 chi 路由和会话，database/migrations 为版本迁移，client/ 为双语 React 界面。浏览器验收在 tests/，Go 测试随包。测试通过临时数据目录或 PostgreSQL 隔离 schema 运行。
