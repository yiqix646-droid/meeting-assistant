# 会议纪要与行动项提取器 — 需求规格

## 目标

将会议录音/录像自动转为文字，并提取结构化会议纪要及可跟踪的行动项。

## 用户场景

1. 用户上传会议音视频文件
2. 系统自动转写并生成纪要
3. 用户查看/编辑纪要，管理行动项

## 数据模型

- meetings — 会议主表
- media_files — 原始/中间文件
- transcripts — 转写结果
- minutes — 会议纪要
- action_items — 行动项
- processing_jobs — 异步任务

## 外部依赖

- FunASR Python HTTP 服务（AutoModel） — 语音转文字
- 阿里云百炼 Qwen — 纪要/行动项提取
- FFmpeg — 视频抽音频、大文件切片

## 非功能需求

- 单用户 MVP，无认证
- 本地 SQL Server 存储
- 异步处理，前端轮询进度（3 秒间隔）
