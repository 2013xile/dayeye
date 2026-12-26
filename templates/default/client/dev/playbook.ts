export type PromptCard = { title: string; prompt: string };
export type Chapter = {
  id: string;
  title: string;
  desc: string;
  cards: PromptCard[];
};

export function getPlaybook(en: boolean): Chapter[] {
  return [
    {
      id: "start",
      title: en ? "Getting Started" : "起步",
      desc: en
        ? "Hand a prompt to your agent and start building."
        : "复制指令给 Agent 直接开工。",
      cards: [
        {
          title: en ? "Build first module" : "构建业务模块",
          prompt: en
            ? "Read AGENTS.md and .agents/skills/. Build [describe your business], replace the starter home, and verify."
            : "阅读 AGENTS.md 与 .agents/skills/，帮我构建 [描述你的业务]，替换默认首页并完成验收。",
        },
        {
          title: en ? "Explore project" : "了解项目结构",
          prompt: en
            ? "Read AGENTS.md and .agents/skills/. Summarize the structure, built-in capabilities, and extensions. Wait for my requirements."
            : "阅读 AGENTS.md 与 .agents/skills/，简述项目结构、内置能力与可扩展项，等我确认需求后再开工。",
        },
      ],
    },
    {
      id: "auth",
      title: en ? "Auth & Access" : "认证与接入",
      desc: en
        ? "Add SSO, verification, and signup policies on demand."
        : "按需开启单点登录、验证与注册策略。",
      cards: [
        {
          title: en ? "Enable SSO" : "接入单点登录",
          prompt: en
            ? "Follow .agents/skills/ to add SSO (GitHub / Google / OIDC) via env vars, adapt the login UI, and verify."
            : "参照 .agents/skills/ 接入单点登录（GitHub / Google / OIDC），通过环境变量自动控制登录入口并验证。",
        },
        {
          title: en ? "Verification & signup policy" : "验证与注册开关",
          prompt: en
            ? "Follow .agents/skills/ to wire mail and verification (links or OTP) with configurable signup and verification switches."
            : "参照 .agents/skills/ 接入邮件与验证（链接或 OTP），并支持可配置的开放注册与邮箱验证开关。",
        },
      ],
    },
    {
      id: "data",
      title: en ? "Database" : "数据库",
      desc: en
        ? "SQLite by default; choose PostgreSQL or MySQL when your project needs it."
        : "默认 SQLite，正式项目可按需选用 PostgreSQL 或 MySQL。",
      cards: [
        {
          title: en ? "Use PostgreSQL / MySQL" : "选用 PostgreSQL / MySQL",
          prompt: en
            ? "Follow .agents/skills/ to configure PostgreSQL (or MySQL) for this project and verify startup with DATABASE_URL."
            : "参照 .agents/skills/ 为当前项目配置 PostgreSQL（或 MySQL）驱动，并用 DATABASE_URL 验证启动与迁移。",
        },
      ],
    },
    {
      id: "cli",
      title: en ? "Agent-Callable CLI" : "Agent 调用与 CLI",
      desc: en
        ? "Business APIs automatically generate OpenAPI and a CLI so agents can operate your app."
        : "业务接口自动生成 OpenAPI 与 CLI，让应用原生可被 Agent 与脚本调用。",
      cards: [
        {
          title: en ? "Verify API & CLI" : "检查接口契约与 CLI",
          prompt: en
            ? "Verify all business endpoints appear in OpenAPI and `go run . cli --help` so agents can call them cleanly, then run full checks."
            : "检查业务接口已纳入 OpenAPI 与 `go run . cli --help`，确保可被 Agent 清晰调用，并执行完整验收。",
        },
      ],
    },
    {
      id: "ship",
      title: en ? "Build & Ship" : "构建与部署",
      desc: en
        ? "Package as one binary. Dev guide is stripped automatically."
        : "单文件交付，开发指南构建时自动剥离。",
      cards: [
        {
          title: en ? "Local commands" : "常用命令",
          prompt: "eye dev\ngo run . cli --help\neye build",
        },
        {
          title: en ? "Production build" : "生产构建验收",
          prompt: en
            ? "Run `eye build`, verify in a fresh data dir, and list deployment env vars."
            : "执行 `eye build`，在干净目录验证启动，并列出部署环境变量。",
        },
      ],
    },
  ];
}
