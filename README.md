# 多模态冠心病筛查系统（毕业设计）

Vue3 + Gin + MySQL + FastAPI（算法 Mock）实现论文所述筛查流程：**临床 45 项指标 + 眼底 OCT/OCTA/投影图**，后端调用 Python `/api/v1/cad/predict` 获取 CAD 概率与风险等级。

## 目录结构

| 目录 | 说明 |
|------|------|
| `cad-screening-server` | Go Gin 后端，JWT、患者/筛查 CRUD、本地上传、`AlgorithmService` 调用 Python |
| `cad-screening-web` | Vue3 + Vite + Element Plus 前端 |
| `cad-screening-algo` | FastAPI 算法服务（确定性 Mock，可替换真模型） |
| `docker-compose.yml` | 一键启动 MySQL + 三服务 |

## 本地开发

### 1. MySQL

创建库 `cad_screening`，配置 `cad-screening-server/config.yaml` 中 `database`。

### 2. 后端

```bash
cd cad-screening-server
go run ./cmd/server
# 默认 http://127.0.0.1:8080
# 首次启动自动迁移表结构并种子：医院 + 管理员 admin / admin123
```

### 3. 算法（Mock）

```bash
cd cad-screening-algo
pip install -r requirements.txt
python -m uvicorn app.main:app --host 0.0.0.0 --port 5000
```

### 4. 前端

```bash
cd cad-screening-web
npm install
npm run dev
# 访问 http://127.0.0.1:5173 ，API 通过 Vite 代理到 8080
```

## Docker

```bash
docker compose up -d --build
```

- 前端：<http://localhost:80>（Nginx 反代 `/api`、`/static` 到 Go）
- 后端：<http://localhost:8080>
- 算法：<http://localhost:5000>

数据库：`root` / `root123`，库名 `cad_screening`。

**注意：** 容器内 `upload.public_base` 默认 `http://localhost:8080`，若 Python 需拉取图像 URL，请改为宿主机或内网可达地址。

## 主要 API（均需 Bearer Token，登录除外）

- `POST /api/v1/auth/login`
- `GET/POST/PUT/DELETE /api/v1/patients`
- `POST /api/v1/patients/:id/medical-history`、`/medication`
- `GET/POST /api/v1/screenings`
- `PUT /api/v1/screenings/:id/clinical`
- `POST /api/v1/screenings/:id/images`（multipart：`file`, `eye_side`, `image_type`）
- `POST /api/v1/screenings/:id/submit`
- `POST /api/v1/screenings/:id/review`
- `GET /api/v1/dashboard/stats`
- `GET /api/v1/admin/users`（管理员 role=1）

## 后续可扩展

- MinIO 对象存储、Redis 会话、异步队列（提交分析）
- 真实权重与 GPU 推理、Grad-CAM 回传 `attention_map_url`
- 报告 PDF 生成与 `report_path`

## 许可证

毕业设计用途，按需修改。
