<a name="readme-top"></a>

<div align="center">

<img src="docs/pictures/banner.png" alt="LitePan" width="100%">

<br>

<a href="https://www.litepan.top"><img src="https://img.shields.io/badge/官网文档-www.litepan.top-6C63FF?style=for-the-badge&labelColor=1B1B2F" alt="官网文档"></a>
&nbsp;
<a href="https://space.bilibili.com/1501989416"><img src="https://img.shields.io/badge/Bilibili-交流与演示-00A1D6?style=for-the-badge&logo=bilibili&logoColor=white&labelColor=1B1B2F" alt="Bilibili"></a>
&nbsp;
<a href="https://hub.docker.com/r/ponphil/litepan"><img src="https://img.shields.io/badge/Docker-ponphil%2Flitepan-2496ED?style=for-the-badge&logo=docker&logoColor=white&labelColor=1B1B2F" alt="Docker"></a>


[![docker-pulls][docker-pulls-shield]][docker-url]
[![version][version-shield]][docker-url]
[![license][license-shield]][license-url]

</div>

<br>

> [!CAUTION]
> 当前仓库是正在开发中的 **Go 版 LitePan**，首次发布可能问题较多，请谨慎测试。
> Python 旧版已归档至 [LitePan-old](https://github.com/Ponphil/LitePan-old)。


<br>

## ▎ 功能简述

<table>
  <tr>
    <td width="50%" valign="top" align="center">
      <h3>多网盘聚合</h3>
      <p align="left">多账号统一管理，一个界面看完。</p>
      <img src="docs/pictures/feature-browser.png" alt="多网盘聚合" height="220">
    </td>
    <td width="50%" valign="top" align="center">
      <h3>跨盘秒传</h3>
      <p align="left">能秒传就秒传，否则自动上传。</p>
      <img src="docs/pictures/feature-crosstransfer.png" alt="跨盘秒传" height="220">
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top" align="center">
      <h3>STRM 直连播放</h3>
      <p align="left">生成 <code>.strm</code>，对接 Emby / Jellyfin。</p>
      <img src="docs/pictures/feature-strm.png" alt="STRM 直连播放" height="220">
    </td>
    <td width="50%" valign="top" align="center">
      <h3>STRM 刮削</h3>
      <p align="left">写 nfo / 海报，海报墙可追更。</p>
      <img src="docs/pictures/feature-strm-scrape.png" alt="STRM 刮削" height="220">
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top" align="center">
      <h3>目录整理</h3>
      <p align="left">TMDB 识别，预览后再归档。</p>
      <img src="docs/pictures/feature-organize.png" alt="目录整理" height="220">
    </td>
    <td width="50%" valign="top" align="center">
      <h3>自动联动</h3>
      <p align="left">整理、STRM、刮削、刷库串起来。</p>
      <img src="docs/pictures/feature-automation.png" alt="自动联动" height="220">
    </td>
  </tr>
</table>

## ▎ 挂载与更多功能

支持 WebDAV 与 FUSE 本地挂载，另有 302 直链、缓存保持、命名对齐、离线下载等能力。

---

## ▎ 快速开始

**Docker Compose 部署** · 本分支（`litepan-openlist`，LitePan + OpenList 一体化）镜像标签为 `latest`；仅 LitePan 的 `litepan` 分支镜像标签为 `litepan`，不要混用

```yaml
services:
  litepan:
    image: ghcr.io/workerspages/litepan:litepan-openlist
    container_name: litepan
    restart: unless-stopped
    ports:
      - "8080:8080"
      # 内置 Magnet 的 TCP/uTP/DHT 监听端口；若在后台修改，需同步调整映射
      - "42069:42069/tcp"
      - "42069:42069/udp"
    environment:
      - TZ=Asia/Shanghai
      # OpenList 管理员密码（默认 openlist，务必修改）
      - OPENLIST_ADMIN_PASSWORD=请改成强密码
      # 可选：外接数据库配置（默认使用内置 SQLite）
      # - LITEPAN_DB_DRIVER=mysql
      # - LITEPAN_DB_DSN=user:password@tcp(host:port)/dbname?charset=utf8mb4&parseTime=true&loc=Local
    volumes:
      - ./data:/app/data
      - ./strm:/app/strm
      - ./mounts:/app/mounts:shared

      # 可选：将 FUSE 读缓存单独映射，建议放到更快的磁盘
      # - ./fuse_read_cache:/app/data/fuse_read_cache
    devices:
      - /dev/fuse:/dev/fuse
    pid: "host"
    privileged: true
    # 没有代理环境的，可以在下方配置tmdb的hosts
    # extra_hosts:
      # - "api.themoviedb.org:这里填写对应的ip"
      # - "image.tmdb.org:这里填写对应的ip"
    # 注意：也可以在程序内「目录整理 → TMDB 设置」填写反代主域名（自动补 /3 与 /t/p），与 hosts 二选一即可
```

## 精简版 Docker Compose 部署
- 只用网页、OpenList、STRM、WebDAV、跨盘转移：这三项都可以删掉，更安全，功能不受影响。
```yaml
services:
  litepan:
    image: ghcr.io/workerspages/litepan:litepan-openlist
    container_name: litepan
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      - TZ=Asia/Shanghai
      - OPENLIST_ADMIN_PASSWORD=改成你的强密码
      - OPENLIST_DATA_DIR=/app/data/lp-bridge-data
    volumes:
      - ./data:/app/data
```



入口：`http://你的IP:8080/` 打开 LitePan（默认管理员 `admin / admin`，登录后立即改密码）；`http://你的IP:8080/OpenList` 打开内置 OpenList（`admin / OPENLIST_ADMIN_PASSWORD` 的值）；`http://你的IP:8080/LitePan` 会跳转回根路径。  
需要 FUSE 时请确保宿主机具备 `/dev/fuse` 权限。

> [!NOTE]
> 若你需要旧版 Python 程序与 Compose 脚本，请前往归档仓库：[LitePan-old](https://github.com/Ponphil/LitePan-old)。

## ▎ 从源码构建

可按 Go 1.27.4 与 Node.js 24 环境构建（与 Dockerfile 一致）。前端源码位于 `web/`，构建输出 `internal/api/web/` 不入库，编译 Go 前必须先构建前端：

```bash
make web
make build          # 需要 FUSE；不使用 FUSE 时用 make build-nofuse
```

`make web` 首次会自动执行 `npm ci` 并生成 `internal/api/web/`；`make build`、`make test`、`make lint` 都已依赖这一步。依赖变更后可显式运行 `make web-install`。如果直接执行 `go build` 或 `go test`，请先运行 `make web`。

也可以手动构建：

```bash
cd web
npm run build
cd ..
go run ./cmd/litepan
```

首次或依赖变更时先在 `web/` 执行 `npm ci`。

## ▎ PaaS 部署（如 Railway）

### 部署步骤

1. Fork 本仓库到你自己的 GitHub 账号。
2. Railway 新建 Project → Deploy from GitHub repo → 选择你的 fork，Railway 会用 Dockerfile 自动构建。
3. 在 Service 的 **Variables** 中按下表添加变量（最小可用：`LITEPAN_LISTEN` + 按需选数据库）。
4. 等待部署完成：公网地址根路径 `/` 是 LitePan，`/OpenList` 是 OpenList，`/LitePan` 跳转回 `/`。
5. **第一时间修改管理员密码**（系统设置 → 账号安全），并把 `OPENLIST_ADMIN_PASSWORD` 也改掉。

### 环境变量

Railway 等 PaaS 平台会在运行时注入 `PORT` 环境变量，并按该端口做健康检查与公网路由；监听地址对不上会导致 502。

| 变量名 | 必填 | 值 / 说明 |
|---|---|---|
| `LITEPAN_LISTEN` | 否 | 监听地址，默认 `:8080`；Railway 上建议填 `:${{PORT}}` 跟随平台注入的端口 |
| `LITEPAN_DB_DRIVER` | 否 | `mysql`（外接 MySQL，推荐，零 Volume）；不填则用内置 SQLite |
| `LITEPAN_DB_DSN` | MySQL 时必填 | `user:password@tcp(host:port)/dbname?charset=utf8mb4&parseTime=true&loc=Local`；Aiven 等强制 TLS 的服务商需追加 `&tls=skip-verify`，端口按服务商控制台的填（通常不是 3306） |
| `TZ` | 否 | 时区，默认 `Asia/Shanghai` |
| `LITEPAN_LOG_LEVEL` | 否 | 日志级别，默认 `info` |
| `OPENLIST_ENABLED` | 否 | 是否启动 OpenList sidecar，默认 `true`（详见下节） |
| `OPENLIST_ADMIN_PASSWORD` | 建议填 | OpenList 管理员密码，默认 `openlist`，**务必修改** |

**外接数据库**：本仓库在原版基础上增加了 MySQL 支持，专为无持久化存储的 PaaS 平台准备。填好 `LITEPAN_DB_DRIVER` + `LITEPAN_DB_DSN` 后程序自动建表，无需挂载 Volume；OpenList sidecar 会自动复用同一个 MySQL（表名前缀 `openlist_`）。

另外注意：

- 若使用内置 SQLite：给 Service 添加一个 **Volume**，挂载路径填 `/app/data`，否则重新部署后数据丢失。
- PaaS 不提供 `privileged` / `/dev/fuse`，FUSE 本地挂载不可用（不影响启动，WebDAV 与 STRM 功能正常）。
- 部署日志里搜 `[start.sh]` 可确认桥接服务 sidecar 是否正常启动；长时间没出现 `桥接服务 sidecar 就绪` 时，它后面会直接打印 OpenList 的报错。


### 分支说明

| 分支 | 内容 | 镜像标签 |
|---|---|---|
| `litepan` | 仅 LitePan，含外接 MySQL 支持 | `ghcr.io/workerspages/litepan:litepan` |
| `litepan-openlist`（本分支，默认分支） | LitePan + 内置 OpenList sidecar，根路径打开 LitePan、`/OpenList` 打开 OpenList | `ghcr.io/workerspages/litepan:latest` |

同步上游时不要直接点 GitHub 的 “Sync fork” 覆盖：本仓库深度定制了数据库层（MySQL 支持）和监听端口，冲突时必须保留 `internal/store/`、`internal/config/` 中的 MySQL 逻辑，再吸收上游新功能。

### 排查

- 打不开页面：确认容器监听 `8080`（`LITEPAN_LISTEN=:8080`，不要只填 `8080`）；Railway 上填 `:${{PORT}}`。
- 重部署后数据丢失：内置 SQLite 未挂 Volume，或 MySQL 变量未生效；检查 `LITEPAN_DB_DRIVER=mysql` 与 `LITEPAN_DB_DSN` 是否成对填写。
- MySQL 连接失败：核对 DSN 的 host/port（云数据库通常不是 3306）；强制 TLS 的服务商在 DSN 末尾追加 `&tls=skip-verify`。
- 管理 API 返回 403：多为默认管理员密码未修改，先改密码再重试。

## ▎ OpenList 一体化（单容器同时跑 LitePan + OpenList）

本镜像内置 OpenList 官方二进制，以 sidecar 方式与 LitePan 跑在同一容器里：**部署一次，同时拥有 LitePan 和 OpenList**，无需再来回改变量、重启切换模式。

### 入口

| 地址 | 打开什么 |
|---|---|
| `https://你的域名/` | LitePan（占根路径） |
| `https://你的域名/LitePan` | 跳转到 `/`（LitePan 前端使用绝对 `/api` 路径，不做完整子路径挂载） |
| `https://你的域名/OpenList` | OpenList 管理界面（常驻入口） |

### 工作原理

- OpenList sidecar 只监听容器内 `127.0.0.1:5244` 的 `/OpenList` 子路径（`site_url` 路径），LitePan 把公网 `/OpenList/*` 反向代理过去；5244 端口本身不对外暴露。
- OpenList 的数据库默认复用 LitePan 的 MySQL（表名前缀 `openlist_`），网盘配置重部署不丢失。
- LitePan 里已有的 OpenList 账号填 `127.0.0.1:5244` 不用改：驱动会自动补 `http://` 和 `/OpenList` 路径。外部 OpenList 地址不受影响。
- 注意：`/OpenList` 是公开入口，会削弱 sidecar 的隐身效果并扩大暴露面；务必把 `OPENLIST_ADMIN_PASSWORD` 改成强密码，并同样修改 LitePan 管理员密码。

### 环境变量

| 变量 | 默认值 | 说明 |
|---|---|---|
| `OPENLIST_ENABLED` | `true` | 是否启动 OpenList sidecar；设 `false` 时 `/OpenList` 返回 503 |
| `OPENLIST_PORT` | `5244` | sidecar 监听端口（仅 127.0.0.1） |
| `OPENLIST_ADMIN_PASSWORD` | `openlist` | OpenList 管理员密码：首次启动据此创建 `admin`，之后每次启动同步，**务必修改**（不改则公开入口等于默认密码） |
| `OPENLIST_DB_DSN` | （空） | 为空时自动复用 LitePan 的 MySQL；无 MySQL 时用容器内 sqlite（重部署后网盘配置丢失） |
| `OPENLIST_DATA_DIR` | `/app/lp-bridge-data` | OpenList 数据目录 |
| `OPENLIST_SETUP_MODE` | `false` | 救援兼容：设 `true` 时只启动 OpenList 并监听 `$PORT` 根路径。日常配置不用它，不要来回切换 |

### 首次使用流程

1. 配好变量并部署：Railway 填 `LITEPAN_LISTEN=:${{PORT}}`；推荐同时配 `LITEPAN_DB_DRIVER=mysql` + `LITEPAN_DB_DSN`（强制 TLS 的服务商在 DSN 末尾加 `&tls=skip-verify`），并改掉 `OPENLIST_ADMIN_PASSWORD`。
2. 打开 `https://你的域名/`，用 `admin / admin` 登录 LitePan，立即修改管理员密码。
3. 打开 `https://你的域名/OpenList`，用 `admin / OPENLIST_ADMIN_PASSWORD` 的值登录，在「存储」里添加网盘。
4. 回 LitePan 添加账号 → OpenList：服务器填 `127.0.0.1:5244`（已有账号保持原样即可），填 OpenList 的账号密码。

### 排查

- `/OpenList` 返回 502：sidecar 未就绪。部署日志里找 `[start.sh]`，长时间没出现 `桥接服务 sidecar 就绪` 时，它后面会打印 OpenList 日志尾部，真实错误都在那。
- `/OpenList` 返回 503：`OPENLIST_ENABLED=false`，改回 `true` 并重部署。
- `/OpenList` 打开是 LitePan 页面：部署的不是 `latest` 一体化镜像，或旧镜像未更新；确认镜像标签并重新部署拉取最新镜像。
- LitePan 里 OpenList 账号连不上：服务器填 `127.0.0.1:5244` 即可，不要填公网域名；核对 OpenList 账号密码与 `OPENLIST_ADMIN_PASSWORD` 是否一致（密码每次启动按变量同步）。
- `OPENLIST_DB_DSN` 如果误填（比如只填了用户名）：脚本会告警并忽略，自动改用 LitePan 的 MySQL。
- 重部署后 OpenList 网盘配置丢失：没配 MySQL 且未挂 Volume，sidecar 在用容器内 sqlite。

### 说明

- OpenList 版本由 Docker 构建参数 `OPENLIST_VERSION` 控制（默认 `latest`，重建镜像即更新；也可 pin 如 `v4.2.10`，手动构建时在 workflow 输入框填写）。
- OpenList 是 AGPL-3.0 协议，本镜像仅打包其官方二进制用于个人部署；公开发布镜像请自行评估协议义务。



## ▎ 内置插件更新

镜像内置了作者发布的全部官方插件（`.lpp` 包），容器启动时自动安装，无持久卷重启也不丢。插件包不放在仓库目录里，而是存在本仓库的 Release 中：构建镜像时自动下载最新 `plugins-*` Release 的全部 `.lpp` 并校验 SHA256。

作者发布新版插件后，更新步骤：

1. 从作者网盘下载新版 `.lpp` 文件。
2. 打开本仓库 **Releases → Draft a new release**，Tag 填递增版本号（如 `plugins-v1.1`），把新版 `.lpp` 拖进附件区，点 **Publish release**。
3. 打开 **Actions** 页，对每个分支的构建工作流点 **Run workflow** 重新构建镜像。
4. 部署平台拉取新镜像并重启，日志出现「已自动安装内置插件」即更新成功。

注意：GitHub 网页上传单文件上限 25 MB，大插件包无法直接传进仓库目录，所以必须走 Release。旧的 `plugins-*` Release 可以保留，构建只取最新一个。

## ▎ 支持

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>支持 LitePan</h3>
      <p>如果这个项目对你有帮助，欢迎点右上角 <strong>Star</strong>，也欢迎自愿赞赏。</p>
      <img src="docs/pictures/wechat-tip.png" alt="微信赞赏" width="260">
    </td>
    <td width="50%" valign="top">
      <h3>赞助致谢</h3>
      <p>感谢每一位支持 LitePan 的朋友。</p>
      <p>完整致谢名单见官方网站：</p>
      <p>
        <a href="https://www.litepan.top/sponsor.html">https://www.litepan.top/sponsor.html</a>
      </p>
    </td>
  </tr>
</table>

## ▎ 反馈

交流请到 <a href="https://space.bilibili.com/1501989416">B 站主页</a>。  
暂不接受公开 PR；有维护意愿请私信。
外部贡献与设计参考见 [ACKNOWLEDGEMENTS.md](./ACKNOWLEDGEMENTS.md)。

---

## ▎ 许可

[PolyForm Noncommercial 1.0.0](./LICENSE) — 个人学习与非商业使用，**禁止商用**。  
第三方依赖见 [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)。请遵守各网盘服务条款与当地法规。

[docker-pulls-shield]: https://img.shields.io/docker/pulls/ponphil/litepan?logo=docker&logoColor=white&style=flat-square
[version-shield]: https://img.shields.io/badge/Version-v1.1.0-6C63FF?style=flat-square
[license-shield]: https://img.shields.io/badge/License-PolyForm%20NC-red?style=flat-square
[docker-url]: https://hub.docker.com/r/ponphil/litepan
[license-url]: ./LICENSE
