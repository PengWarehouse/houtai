# goProject 部署手册

> 适用版本：Go 后端 + Vue3 / Element Plus 后台（含系统管理、AI 问询、资讯、门店、首页装修与文件上传）。
> 覆盖本地开发启动与宝塔面板生产部署；所有密码、密钥、IP 均用占位符，请按实际填写。

---

## 一、项目概览

| 项目 | 说明 |
| --- | --- |
| 后端 | Go `net/http` + `go-sql-driver/mysql` + JWT v5 + bcrypt，分层为 handler → service → repository |
| 前端 | Vue 3 + Element Plus + Pinia + Vue Router（history 模式）+ Vite |
| 数据库 | MySQL 5.7+（推荐 8.0），库名 `mydb`，排序规则 `utf8mb4_unicode_ci` |
| 响应约定 | HTTP 200/201/4xx/5xx；业务壳 `{code, message, data}`，`code=200` 成功、`code=0` 失败并弹出后端 message |
| 文件存储 | 上传的图片/视频落盘到 `uploads/年月/`，数据库只存 URL 引用（在 `home_decoration` 的 JSON 中） |
| 认证 | 登录后签发 JWT（Bearer），前端存 localStorage；超级管理员默认拥有全部菜单权限 |

### 源码目录

```
goProject/
├── cmd/server/main.go      # 后端启动装配
├── cmd/migrate/main.go     # 数据库迁移（按序执行 db/*.sql）
├── configs/.env.example    # 配置模板；真实配置放 configs/.env（不入 Git）
├── db/                     # schema.sql / seed.sql / menu.sql / role.sql
├── internal/               # auth / config / handler / service / repository
├── pkg/                    # httpx（响应封装）、password（bcrypt）
├── admin-web/              # Vue3 前端源码，npm run build 产出 dist/
├── uploads/                # 首页装修上传的图片与视频（服务端运行时自动生成）
└── docs/                   # 文档与学习手册
```

---

## 二、环境要求

| 组件 | 本地开发 | 生产服务器 |
| --- | --- | --- |
| Go | 1.22+（项目使用 `"POST /api/xxx"` 路由语法） | 只需本地交叉编译，服务器不装 Go |
| Node.js | 20.19+ 或 22.12+（Vite 8 要求） | 只需本地构建，服务器不装 Node |
| MySQL | 5.7+，推荐 8.0 | 宝塔 MySQL 5.7 / 8.0 均可 |
| Web 服务 | Vite dev server | 宝塔 Nginx + Supervisor |

> 本机 Go 若未加入 PATH，命令中用完整路径 `"C:\Program Files\Go\bin\go.exe"`（PowerShell 调用带空格路径需加 `&`）。

---

## 三、数据库准备

### 1. 建库

MySQL 5.7 与 8.0 通用（排序规则统一为 `utf8mb4_unicode_ci`，不使用 MySQL 8 专有的 `utf8mb4_0900_ai_ci`）：

```sql
CREATE DATABASE IF NOT EXISTS mydb
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;
```

宝塔面板：数据库 → 添加数据库 → 库名 `mydb`、字符集 `utf8mb4`、排序规则 `utf8mb4_unicode_ci`；会自动生成独立数据库用户（如 `pty`），**记下用户名和密码**填到 `.env` 的 `DB_USER` / `DB_PASSWORD`，不要用 `root` 去连（宝塔 root 密码与站点库密码通常不同）。

### 2. 建表清单（共 7 张）

迁移程序 `cmd/migrate` 按固定顺序执行 4 个脚本，**全部使用 `CREATE TABLE IF NOT EXISTS` / `INSERT IGNORE`，可反复执行**：

| 顺序 | 脚本 | 表 | 作用 |
| --- | --- | --- | --- |
| 1 | `db/schema.sql` | `users` | 用户账号（含超管） |
| | | `info_items` | AI 提取后勾选入库的新闻/视频 |
| | | `shops` | 门店信息 |
| | | `home_decoration` | 首页装修配置（草稿 + 已发布双 JSON，单行 id=1） |
| 2 | `db/seed.sql` | — | 插入预置超管 `admin` / `Admin@123456` |
| 3 | `db/menu.sql` | `menus` | 菜单树与初始菜单（含首页装修 id 12/13） |
| 4 | `db/role.sql` | `roles`、`role_menus` | 内置角色与演示授权 |

> 顺序不可乱：`role.sql` 清理 `role_menus` 并给 menu_id 授权，必须在 `menu.sql` 之后执行。

---

## 四、后端配置 `configs/.env`

复制 `configs/.env.example` 为 `configs/.env`，按实际填写。**该文件含密钥，已被 `.gitignore` 忽略，严禁提交仓库。**

```ini
APP_NAME=goProject
APP_ENV=prod
APP_HOST=0.0.0.0
APP_PORT=8080
LOG_LEVEL=info
SHUTDOWN_TIMEOUT_SEC=10

# 数据库：填宝塔为该库创建的用户，不要用 root
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=<数据库用户>
DB_PASSWORD=<数据库密码>
DB_NAME=mydb
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME_SEC=1800
DB_CONNECT_TIMEOUT_SEC=5

# JWT：必须固定一个长随机串，否则每次重启所有用户 token 失效
JWT_SECRET=<用 openssl rand -hex 32 生成>
JWT_EXPIRE_HOURS=12

# 跨域：前后端同域走 /api 反代时无需配置；分域部署才填前端来源
CORS_ALLOW_ORIGINS=http://<前端域名>

# DeepSeek 密钥只放后端，不填则 AI 接口返回「AI 服务未配置密钥」
DEEPSEEK_API_KEY=<可选>
DEEPSEEK_BASE_URL=https://api.deepseek.com
DEEPSEEK_MODEL=deepseek-chat
DEEPSEEK_TIMEOUT_SEC=60

# 首页装修上传目录（相对启动工作目录）
UPLOAD_DIR=uploads
UPLOAD_PUBLIC_PREFIX=/api/uploads
UPLOAD_MAX_IMAGE_MB=10
UPLOAD_MAX_VIDEO_MB=100
```

**关键规则**

- `KEY=VALUE` 等号两边不要留空格；行首 `#` 是注释；含 `#` `=` 等特殊字符的密码用双引号包起来。
- `config.Load()` 默认读**相对路径** `configs/.env`，所以**必须在项目根目录启动**（本地 `D:\study\goProject`，服务器 `/www/wwwroot/goProject`）。可用 `ENV_FILE=/绝对路径/.env` 覆盖。
- 优先级：进程环境变量 > `configs/.env` > 代码默认值。文件缺失不报错，会静默使用默认 `root` + 空密码，到连库时才暴露。
- `UPLOAD_PUBLIC_PREFIX` 同时决定上传返回 URL 和后端静态文件路由，改动后无需改代码，但要同步 Nginx 反代路径。

---

## 五、本地开发启动

```bash
# 1. 进入项目根目录
cd /d/study/goProject

# 2. 建表并初始化数据（可重复执行）
"C:/Program Files/Go/bin/go.exe" run ./cmd/migrate

# 3. 启动后端，保持这个终端运行（监听 APP_PORT，默认 1104）
"C:/Program Files/Go/bin/go.exe" run ./cmd/server

# 4. 另开一个终端，启动前端（监听 5173，/api 自动代理到 1104）
cd /d/study/goProject/admin-web
npm install        # 首次或换机时执行
npm run dev
```

浏览器打开 `http://localhost:5173`，用 `admin` / `Admin@123456` 登录（首次登录后请立即改密）。

验证后端：

```bash
curl http://127.0.0.1:1104/healthz
# {"code":200,"message":"healthy","data":{"db":"up"}}
```

> 日复一日只需保持「后端终端 + 前端终端」两个常驻进程。改 Go 代码需 `Ctrl+C` 重启后端；改 Vue 代码热更新即可。

---

## 六、宝塔面板生产部署

### 整体架构

```
浏览器 ──80/443──> Nginx 站点（托管 admin-web/dist 静态文件）
                        │
                        └─ /api/* ──反代──> 127.0.0.1:8080（Go 后端，Supervisor 守护）
                                                  │
                                       MySQL 127.0.0.1:3306 (mydb)
                                       uploads/（本地磁盘，随项目目录）
```

前后端同源走 `/api`，因此前端 `.env.production` 保持 `VITE_API_BASE_URL=/api` **无需填公网 IP**，也不产生跨域。后端端口不必对公网开放（安全组只放行 80/443 与 SSH/宝塔端口）。

### 步骤 1：本地交叉编译 Linux 二进制

**Git Bash**（推荐）：

```bash
cd /d/study/goProject
GOOS=linux GOARCH=amd64 "C:/Program Files/Go/bin/go.exe" build -o bin/server-linux ./cmd/server
GOOS=linux GOARCH=amd64 "C:/Program Files/Go/bin/go.exe" build -o bin/migrate-linux ./cmd/migrate
```

**PowerShell**（不能用 `GOOS=linux` 前缀语法）：

```powershell
cd D:\study\goProject
$env:GOOS = "linux"
$env:GOARCH = "amd64"
& "C:\Program Files\Go\bin\go.exe" build -o bin/server-linux ./cmd/server
& "C:\Program Files\Go\bin\go.exe" build -o bin/migrate-linux ./cmd/migrate
Remove-Item Env:GOOS
Remove-Item Env:GOARCH
```

输出名**不要带 `.exe`**。

### 步骤 2：本地构建前端

```bash
cd /d/study/goProject/admin-web
npm run build
```

产出 `admin-web/dist/`（含 `index.html`、`assets/`）。

### 步骤 3：上传到服务器

目标目录结构：

```
/www/wwwroot/goProject/
├── bin/server-linux      # 本地交叉编译后上传，chmod +x
├── bin/migrate-linux     # 本地交叉编译后上传，chmod +x
├── configs/.env          # 服务器上新建，填服务器自己的数据库信息
├── db/                   # 上传整个目录：migrate 运行时要读 SQL
└── uploads/              # 运行时自动创建，需可写权限
```

其中**只有 `configs/.env` 在服务器上现场新建**，其余均从本地上传；切勿把本地 `.env` 直接传上去（本地库账号/密码与服务器不同）。

```bash
chmod +x /www/wwwroot/goProject/bin/server-linux /www/wwwroot/goProject/bin/migrate-linux
```

### 步骤 4：首次迁移与前台验证

```bash
cd /www/wwwroot/goProject                 # 必须是项目根目录
./bin/migrate-linux                        # 建 7 张表 + 初始数据
./bin/server-linux                         # 前台启动，看到 server starting 即成功
```

另开终端验证：

```bash
curl http://127.0.0.1:8080/healthz
```

前台运行关掉终端即停，确认无误后 `Ctrl+C` 停掉，交给 Supervisor 托管。

### 步骤 5：Supervisor 守护后端

宝塔 → 软件商店 → 安装 **Supervisor** → 添加守护进程：

| 字段 | 填写 |
| --- | --- |
| 名称 | `go-server` |
| 启动命令 | `/www/wwwroot/goProject/bin/server-linux` |
| 工作目录 | `/www/wwwroot/goProject`（**必须根目录**，否则读不到 `.env` 与 `db/`） |
| 运行用户 | `root` |
| 进程数量 | `1` |

也可命令行：`supervisorctl restart go-server`。日志中出现 `server starting` 即运行正常。

### 步骤 6：建立前端站点

宝塔 → 网站 → 添加站点 → 项目类型选 **HTML项目**：

| 字段 | 填写 |
| --- | --- |
| 域名 | 服务器公网 IP 或已解析域名 |
| 根目录 | 默认如 `/www/wwwroot/<域名>` |
| 数据库 | 不创建（已建好 `mydb`） |

把 `admin-web/dist/` **里面的内容**（`index.html` + `assets/`，不是 `dist` 目录本身）上传到站点根目录。

### 步骤 7：配置 Nginx 反代

> 不要用宝塔「添加反向代理」弹窗——那是整站反代，会导致前端页面打不开。要改**站点自己的配置文件**：站点 → 设置 → 配置文件（对应 `/www/server/panel/vhost/nginx/<域名>.conf`），不要改全局 `nginx.conf`。

在 `server { }` 块内加入：

```nginx
# 前端 history 路由回退：刷新子页面不 404
location / {
    try_files $uri $uri/ /index.html;
}

# 只把 API 转给 Go 后端（proxy_pass 末尾不要加斜杠，否则会吃掉 /api 前缀）
location /api/ {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    client_max_body_size 110m;
}
```

保存后验证并重载：

```bash
nginx -t && nginx -s reload
```

`client_max_body_size` 需大于 `UPLOAD_MAX_VIDEO_MB`（默认 100MB），否则上传视频会报 413。

### 步骤 8：放行端口

云服务器安全组 + 宝塔系统防火墙，放行 **80 / 443**（以及 SSH 与宝塔面板端口）。后端 8080 走 Nginx 内部回环，无需对外开放。

验证：`curl http://<公网IP>/healthz` 应返回 `{"code":200,...,"data":{"db":"up"}}`；浏览器访问 `http://<公网IP>` 应出现登录页且能登录。

---

## 七、上传文件与备份

- 文件本体存在 `/www/wwwroot/goProject/uploads/YYYYMM/<随机名>.<扩展名>`，经 `GET /api/uploads/...` 公开读取（小程序加载图片无需 token）。
- 数据库不存文件二进制，只存 URL 字符串（`home_decoration.draft_json` / `published_json`）。
- 「素材库」接口 `GET /api/upload/files` 是实时扫描 `uploads/` 目录得到的，最多列出最近 200 个图片/视频；手动增删磁盘文件会直接反映在素材库中，删除文件会导致数据库里的旧 URL 变成死链。
- **务必配置备份**：宝塔 → 计划任务 → 备份目录，定期备份 `/www/wwwroot/goProject/uploads/` 与 MySQL `mydb`。
- 单服务器 + 低并发场景用本地磁盘即可，无需购买云存储；将来若上多台服务器/负载均衡、需要 CDN 或要求多副本，再接入对象存储（OSS/COS）——只需替换 `internal/service/upload.go` 的 `save()` 实现，返回 URL 的字段无需改动。

---

## 八、日常更新发布流程

代码有更新时按此顺序操作：

1. 本地重新交叉编译 `server-linux` / `migrate-linux`，重新 `npm run build`；
2. 上传新的二进制到 `bin/`、新的 `dist/` 内容到站点根目录，重新 `chmod +x`；
3. 若 `db/*.sql` 有变更，在根目录执行 `./bin/migrate-linux`（幂等，不会覆盖已有数据；注意 `INSERT IGNORE` 不会更新已存在的配置行）；
4. 宝塔 Supervisor 重启 `go-server` 使新二进制和 `.env` 生效；
5. `curl http://127.0.0.1:8080/healthz` 与浏览器登录双重验证。

> 修改 `configs/.env`（如新增 DeepSeek key、调整上传上限）只需重启 `go-server`，无需重新编译。

---

## 九、主要接口一览

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/healthz` | 存活探针 + Ping 数据库（不可用返回 503） |
| GET | `/api/info` | 服务与数据库版本信息 |
| POST | `/api/login` | 登录，返回 JWT |
| GET | `/api/profile` / POST `/api/password` | 当前用户 / 修改密码 |
| GET/POST/PUT/DELETE | `/api/menus`、`/api/users`、`/api/roles` | 菜单、用户、角色 RBAC |
| POST | `/api/ai/chat`、`/api/ai/extract` | AI 问询、候选资讯提取 |
| GET/POST | `/api/info/items` | 资讯列表（真分页，默认 50）、勾选入库 |
| POST | `/api/shops`、`/api/updateShop`、`/api/deleteShop` | 门店新增、修改、删除（请求体含 `id` 等字段） |
| GET/PUT | `/api/home/decoration` | 首页装修读取/保存草稿，`?version=published` 读线上版 |
| POST | `/api/home/decoration/publish` | 发布草稿到线上版 |
| POST | `/api/upload/image`、`/api/upload/video` | 上传文件，表单字段名 `file` |
| GET | `/api/upload/files` | 素材库（已上传文件列表） |
| GET | `/api/uploads/*` | 上传文件静态访问（免登录） |

除 `/healthz`、`/api/hello`、`/api/info`、`/api/login`、`/api/uploads/*` 外均需 `Authorization: Bearer <token>`。

---

## 十、常见问题排查

| 现象 | 根因 | 处理 |
| --- | --- | --- |
| `Access denied ... using password: NO` | 未在根目录运行，读不到 `configs/.env`，用了默认空密码 | 回到项目根目录用 `./bin/server-linux` 启动；Supervisor 工作目录设根目录 |
| `Access denied ... using password: YES` | `DB_USER` / `DB_PASSWORD` 填错 | 宝塔数据库列表核对独立用户与完整密码（点眼睛图标） |
| `chmod: No such file or directory` | 二进制还没上传到服务器 `bin/` | 先上传 `server-linux` / `migrate-linux` 再 chmod |
| 站点打开是 Nginx 默认页 / 404 | 前端 `dist` 未传到站点根目录，或 80 未放行 | 上传 `index.html` + `assets/`；检查安全组与防火墙 |
| 前端出来但接口 404 / 一直转圈 | 没配 `/api` 反代，`proxy_pass` 多了尾斜杠，或后端没跑 | 检查站点 Nginx 配置与 `/healthz`；`proxy_pass` 末尾不加 `/` |
| `401 Unauthorized` | 密码错；或 `.env` 未固定 `JWT_SECRET`，重启后旧 token 失效 | 核对账号密码；固定 `JWT_SECRET` 后重启并重新登录 |
| 提示「AI 服务未配置密钥」 | 改的是 `.env.example`，或改完没重启 | 改 `configs/.env` 的 `DEEPSEEK_API_KEY` 并重启服务，启动日志不应再出现 WARN |
| 上传视频报 413 | Nginx `client_max_body_size` 小于视频上限 | 调大站点配置（如 `110m`）并 reload |
| 上传大视频前端报超时 | 前端默认 15s 超时 | 已在 `api/index.js` 对上传与 AI 接口放宽超时；确认前端为最新构建 |
| CORS 报错 | 前后端分域但未配置白名单 | 优先同域 `/api` 反代；分域时在 `CORS_ALLOW_ORIGINS` 填前端来源（勿留 `*11` 类笔误） |
| 刷新子页面 404 | 未配置 history 路由回退 | Nginx 加 `try_files $uri $uri/ /index.html;` |
| 上传图片裂开 | 上传目录被删或迁移时漏传 `uploads/` | 恢复文件并重新在装修页选择素材保存草稿 |

---

## 十一、部署检查清单

- [ ] MySQL 已建 `mydb`，排序规则 `utf8mb4_unicode_ci`
- [ ] `configs/.env` 填好数据库用户/密码、固定 `JWT_SECRET`（可选 DeepSeek key）
- [ ] 执行 `migrate` 成功，7 张表齐全
- [ ] `curl http://127.0.0.1:<APP_PORT>/healthz` 返回 `db: up`
- [ ] Supervisor 守护进程运行中，工作目录为项目根目录
- [ ] 前端 `dist` 已上传到站点根目录，`/api` 反代与 history 回退已配置并执行 `nginx -t`
- [ ] 安全组/防火墙放行 80/443
- [ ] 浏览器访问公网 IP，登录、菜单、资讯、首页装修与上传均正常
- [ ] 已为 `uploads/` 与 `mydb` 配置定期备份
