# 会议纪要与行动项提取器

自动将会议音视频转写为文字，并通过 AI 提取结构化会议纪要及行动项。

## 技术栈

- **前端**: Vue 3 + Element Plus + Vite
- **后端**: Go + Gin + GORM
- **数据库**: SQL Server（本地）
- **语音转写**: FunASR AutoModel（Python HTTP 服务）
- **智能提取**: 阿里云百炼 Qwen（OpenAI 兼容接口）
- **音视频处理**: FFmpeg

## 功能

- 上传音频/视频文件（mp3、wav、mp4、mov 等）
- 自动抽取音频、语音转写（带时间戳）
- AI 生成会议纪要（摘要、议题、决议）
- 自动提取行动项（负责人、截止日期、优先级）
- 会议列表、详情查看、纪要编辑
- 行动项看板（跨会议管理）

## 前置要求

1. **Go** 1.22+
2. **Node.js** 18+
3. **Python** 3.9+（FunASR 转写服务）
4. **SQL Server**（本地实例或 Docker）
5. **FFmpeg**（已加入 PATH）
6. **百炼 API Key**（Qwen 纪要提取）

## 快速开始

### 1. 配置环境变量

```bash
cp .env.example .env
# 编辑 .env，填入数据库密码和百炼 API Key
```

### 2. 创建数据库

```sql
CREATE DATABASE meeting_assistant;
```

### 3. 启动 FunASR Python 服务

```bash
cd funasr-service
pip install -r requirements.txt
# 可选：cp .env.example .env 修改模型名
python main.py
```

服务默认监听 `http://127.0.0.1:8001`，首次启动会下载模型，耗时较长。

健康检查：`curl http://127.0.0.1:8001/health`

### 4. 启动 Go 后端

```bash
cd backend
go run ./cmd/server/
```

确保 `.env` 中：

```env
FUNASR_API_URL=http://127.0.0.1:8001
STORAGE_PATH=./storage
```

Go 后端会将归一化后的 wav **本地绝对路径**传给 Python 服务，两者需在同一台机器（或共享 storage 目录）。

### 5. 启动前端

```bash
cd frontend
npm install
npm run dev
```

访问 `http://localhost:5173`

## 架构说明

```
前端 → Go API → Worker
                  ├─ FFmpeg 归一化音频
                  ├─ HTTP POST → funasr-service (AutoModel.generate)
                  └─ 百炼 Qwen 提取纪要
```

FunASR Python 服务 API：

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 健康检查 |
| POST | `/transcribe` | 转写，Body: `{"audio_path": "...", "batch_size_s": 300}` |

## 后端 API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 健康检查 |
| POST | `/api/v1/meetings` | 创建会议（multipart 上传） |
| GET | `/api/v1/meetings` | 会议列表 |
| GET | `/api/v1/meetings/:id` | 会议详情 |
| GET | `/api/v1/meetings/:id/status` | 处理进度 |
| PUT | `/api/v1/meetings/:id/minutes` | 编辑纪要 |
| POST | `/api/v1/meetings/:id/reprocess` | 重新 AI 提取 |
| DELETE | `/api/v1/meetings/:id` | 删除会议 |
| GET | `/api/v1/action-items` | 行动项列表 |
| PUT | `/api/v1/action-items/:id` | 更新行动项 |

## Docker 部署

```bash
docker compose up -d
```

FunASR Python 服务建议在宿主机运行（需 GPU/CPU 算力），Docker 内 Go 后端通过 `host.docker.internal:8001` 访问。

## 注意事项

- 先启动 `funasr-service`，再启动 Go 后端
- 确保 FFmpeg 已安装：`ffmpeg -version`
- 超长音频会自动切片后逐段转写并合并
- 百炼 API Key 请妥善保管，不要提交到版本库
