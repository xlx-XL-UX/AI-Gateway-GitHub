# AI Gateway

基于 New API 二次开发的 AI API 中转站，包含独立 React 前端、OpenAI 兼容网关、渠道与模型管理、用户与额度管理、请求日志及内部测试合规模块。

## 功能

- OpenAI 兼容接口与多模型渠道转发
- 用户、令牌、额度、模型、渠道和日志管理
- 用户协议、隐私政策、AI 免责声明和跨境提示
- 协议同意拦截、基础内容安全与管理员审计
- Docker Compose、PostgreSQL、Redis 和 Nginx 部署支持

## 技术栈

- 前端：React、Vite、Tailwind CSS
- 后端：Go、Gin、GORM
- 数据：PostgreSQL、Redis
- 部署：Docker Compose、Nginx

## 目录

- `src/`：独立 React 前端源码
- `backend/`：New API 二次开发源码及内置管理前端
- `backend/deploy/`：部署与 Nginx 配置模板
- `package-and-upload.ps1`：Windows 打包上传脚本

## 本地运行

独立前端：

```bash
npm install
npm run dev
```

完整 New API 推荐使用 Docker。先复制示例环境文件并填写本地测试值：

```bash
cd backend
cp .env.production.example .env.production
docker compose --env-file .env.production up -d --build
```

默认服务地址为 `http://localhost:3000`。

## 环境变量

主要变量包括 `SERVER_ADDRESS`、`SQL_DSN`、`REDIS_CONN_STRING`、`SESSION_SECRET` 和 `CRYPTO_SECRET`。内部测试开关包括 `INTERNAL_TEST_MODE`、`REGISTER_ENABLED`、`PAYMENT_ENABLED` 和 `CROSS_BORDER_DEFAULT`。

`.env.example` 和 `.env.production.example` 仅提供占位值。不要提交真实 `.env`、模型 API Key、数据库密码或会话密钥。

## 添加模型渠道

管理员登录后进入“渠道管理”添加上游地址和密钥，选择模型并测试渠道；随后在“系统设置 -> 分组与模型定价设置”配置价格或倍率。模型名称必须与上游名称一致。

## 服务器部署

1. 在服务器安装 Docker、Docker Compose 和 Nginx。
2. 创建并填写 `backend/.env.production`。
3. 执行 `docker compose --env-file .env.production up -d --build`。
4. 使用 Nginx 反向代理到 `127.0.0.1:3000`。

也可按需调整 `backend/deploy-server.sh` 和 `backend/deploy/internal-test/nginx/` 中的模板。

## 内部测试版

默认示例配置关闭公开注册、支付、邀请返佣和跨境模型，仅适合受邀内部测试。正式运营前应完成域名、HTTPS、备案、正式法律文本、内容安全和支付合规配置。

## 安全提醒

- 不要提交真实环境文件、数据库、日志或上传内容。
- 不要在源码中硬编码 API Key、服务器密码或加密密钥。
- 上线前生成独立高强度密钥，并限制数据库、Redis 和后端端口的公网访问。

