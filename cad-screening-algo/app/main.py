"""
冠心病多模态筛查 - 算法服务（CHDNet真实模型）
启动时加载CHDNet + BiomedBERT，提供 /api/v1/cad/predict 推理接口。
"""
import logging
import time
from contextlib import asynccontextmanager
from typing import Any, Dict, Optional

from fastapi import FastAPI
from pydantic import BaseModel, Field

from .inference import get_service, init_service

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(name)s] %(levelname)s: %(message)s",
)
logger = logging.getLogger("cad-algo")


# ── 请求/响应模型 ─────────────────────────────────────────────────
class PredictRequest(BaseModel):
    patient_id: str
    screening_id: str
    clinical_data: Dict[str, Any] = Field(default_factory=dict)
    retinal_images: Dict[str, Any] = Field(default_factory=dict)
    model_version: str = "v1.0"


class PredictResult(BaseModel):
    cad_probability: float
    cad_result: int
    risk_level: int
    confidence: float
    model_version: str
    processing_time_ms: int
    attention_map_url: Optional[str] = None
    detail: Dict[str, Any] = Field(default_factory=dict)


class PredictResponse(BaseModel):
    code: int = 0
    message: str = "success"
    data: PredictResult


# ── 生命周期：启动时加载模型 ──────────────────────────────────────
@asynccontextmanager
async def lifespan(app: FastAPI):
    logger.info("开始加载CHD模型...")
    init_service()
    logger.info("CHD模型加载完成，服务就绪")
    yield


app = FastAPI(title="CAD Screening Algo", version="2.0.0", lifespan=lifespan)


@app.get("/health")
def health():
    return {"status": "ok"}


@app.post("/api/v1/cad/predict", response_model=PredictResponse)
def predict(req: PredictRequest):
    t0 = time.perf_counter()

    svc = get_service()
    result = svc.predict(req.clinical_data, req.retinal_images)

    ms = int((time.perf_counter() - t0) * 1000)

    return PredictResponse(
        data=PredictResult(
            cad_probability=result["cad_probability"],
            cad_result=result["cad_result"],
            risk_level=result["risk_level"],
            confidence=result["confidence"],
            model_version=req.model_version + "-chdnet",
            processing_time_ms=ms,
            attention_map_url=None,
            detail=result["detail"],
        )
    )


if __name__ == "__main__":
    import uvicorn

    uvicorn.run("app.main:app", host="0.0.0.0", port=5000, reload=True)
