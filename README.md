# BlurayRemux

BlurayRemux 是一个用于蓝光光盘 Remux 的 Web 工具。本项目基于 [guowanghushifu/mkv-maker](https://github.com/guowanghushifu/mkv-maker)，提供网页界面来检查蓝光来源、选择播放列表和轨道，并调用 MakeMKV 输出 MKV 文件。

## 功能

- 支持蓝光目录（包含 `BDMV`）和 ISO 镜像。
- 使用 BDInfo 文本辅助识别播放列表、音轨和字幕轨道信息。
- 生成 MKV 时保留并整理轨道名称、语言等元数据。
- MakeMKV 执行期间不再修改系统日期或时间。
- 可通过登录密码保护 Web 界面。

## Docker Compose 部署

需要安装 Docker Engine 和 Docker Compose。以下示例适用于 Linux 主机；将蓝光输入目录和输出目录改成自己的实际路径。

在项目目录创建 `.env`：

```dotenv
APP_PASSWORD=请替换为强密码
```

创建 `compose.yaml`：

```yaml
services:
  blurayremux:
    image: zhynie/mkv-remux-web:latest
    container_name: blurayremux
    restart: unless-stopped
    ports:
      - "38080:8080"
    environment:
      APP_PASSWORD: ${APP_PASSWORD:?请先在 .env 中设置 APP_PASSWORD}
      # 可选：MakeMKV 付费注册码
      # MAKEMKV_PAID_KEY: "你的注册码"
      # 直接通过 HTTP 访问时设为 0；经 HTTPS 访问时设为 1
      SESSION_COOKIE_SECURE: "0"
    volumes:
      - ./data:/app/data
      - ./config:/config
      - /path/to/bluray:/bd_input:rshared
      - /path/to/remux-output:/remux
```

拉取最新镜像并启动：

```bash
docker compose pull
docker compose up -d
```

浏览器访问 `http://服务器地址:38080`，使用 `.env` 中设置的密码登录。把蓝光目录或 ISO 放在映射到 `/bd_input` 的目录中，并在网页中按提示选择来源、提供对应的 BDInfo 文本和设置输出。

## 配置说明

- `APP_PASSWORD`：必填，Web 登录密码。
- `MAKEMKV_PAID_KEY`：可选。设置后，容器启动时将注册码写入 `/config/settings.conf`，不再依赖 Beta Key 获取与定时刷新。
- `SESSION_COOKIE_SECURE`：默认为 `0`。通过 HTTPS 或 HTTPS 反向代理访问时设为 `1`。
- `/app/data`：应用日志目录。
- `/config`：MakeMKV 配置目录。
- `/bd_input`：放置蓝光目录和 ISO 文件的输入挂载点。
- `/remux`：输出目录。

## 本地构建脚本

也可以使用仓库脚本构建和运行：

```bash
./scripts/docker-build.sh
APP_PASSWORD='请替换为强密码' ./scripts/docker-run.sh
```

`docker-build.sh` 支持通过 `IMAGE_TAG` 指定镜像标签；`NO_CACHE=1` 可禁用构建缓存，`PLATFORMS` 可指定 Buildx 平台，`PUSH=1` 可推送带仓库前缀的镜像。`docker-run.sh` 默认把当前目录下的 `.config` 映射到 `/config`，也可用 `CONFIG_HOST_DIR` 指定宿主机配置目录。

## 注意事项

- 请提供与来源对应的 BDInfo 文本，以便正确识别播放列表及轨道信息。
- 项目目前仅在 Debian 12/13 上进行过测试；其他 Linux 发行版和 NAS 环境尚未完整验证。
- `APP_PASSWORD` 和注册码请自行保管，不要提交到 Git 仓库。
