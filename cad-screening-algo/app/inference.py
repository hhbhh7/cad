"""
CHD模型推理服务：加载CHDNet + BiomedBERT，提供predict接口。
"""
import logging
import os
from typing import Any, Dict, Optional

import torch
from transformers import AutoModel, AutoTokenizer

from .network.chdnet34 import CHDNet
from .preprocess import (
    build_clinical_text,
    build_numerical_features,
    download_and_preprocess_image,
)

logger = logging.getLogger(__name__)


class CHDInferenceService:
    """CHDNet多模态推理服务（单例）。"""

    def __init__(
        self,
        model_path: str,
        bert_path: str,
        device: str = "auto",
        max_length: int = 480,
    ):
        if device == "auto":
            self.device = torch.device("cuda:0" if torch.cuda.is_available() else "cpu")
        else:
            self.device = torch.device(device)

        logger.info("使用设备: %s", self.device)

        # ── 加载BiomedBERT ─────────────────────────────────────────
        logger.info("加载BiomedBERT: %s", bert_path)
        self.tokenizer = AutoTokenizer.from_pretrained(bert_path)
        self.bert_model = AutoModel.from_pretrained(bert_path)
        self.bert_model.to(self.device)
        self.bert_model.eval()
        for p in self.bert_model.parameters():
            p.requires_grad = False
        logger.info("BiomedBERT 加载完成")

        # ── 加载CHDNet ─────────────────────────────────────────────
        logger.info("加载CHDNet: %s", model_path)
        opt = _make_opt()
        self.model = CHDNet(opt).to(self.device)
        checkpoint = torch.load(model_path, map_location=self.device, weights_only=False)
        self.model.load_state_dict(checkpoint["main_model"])
        self.model.eval()
        logger.info("CHDNet 加载完成")

        self.max_length = max_length

    def predict(
        self,
        clinical_data: Dict[str, Any],
        retinal_images: Dict[str, Any],
    ) -> Dict[str, Any]:
        """
        执行CHD预测。

        参数:
            clinical_data: Go后端发来的临床数据flat dict
            retinal_images: {"left_eye": {"oct": url, ...}, "right_eye": {"oct": url, ...}}

        返回:
            {"cad_probability": float, "cad_result": int, "risk_level": int,
             "confidence": float, "detail": dict}
        """
        # 构建数值特征
        numerical = build_numerical_features(clinical_data).to(self.device)  # (1, 103)

        # 构建文本特征
        text = build_clinical_text(clinical_data)
        lang_embedding = self._encode_text(text)  # (1, 2304)

        # 处理每只眼睛的图像
        probs = []
        eye_names = []
        eyes_data = [
            ("left_eye", retinal_images.get("left_eye", {})),
            ("right_eye", retinal_images.get("right_eye", {})),
        ]

        with torch.no_grad():
            for eye_name, eye_imgs in eyes_data:
                img_oct = download_and_preprocess_image(eye_imgs.get("oct"))
                img_octa = download_and_preprocess_image(eye_imgs.get("octa"))
                img_proj = download_and_preprocess_image(eye_imgs.get("projection"))

                if img_oct is None or img_octa is None or img_proj is None:
                    logger.warning("眼睛 %s 图像不完整，跳过", eye_name)
                    continue

                img_oct = img_oct.to(self.device)
                img_octa = img_octa.to(self.device)
                img_proj = img_proj.to(self.device)

                _, _, _, _, output = self.model(
                    img_oct, img_octa, img_proj, numerical, lang_embedding
                )
                prob = torch.softmax(output, dim=1)[0, 1].item()
                probs.append(prob)
                eye_names.append(eye_name)
                logger.info("眼睛 %s 预测概率: %.4f", eye_name, prob)

        is_fallback = False
        if not probs:
            # 无有效图像，仅用数值+文本特征做兜底（给中间概率）
            logger.warning("无有效图像，使用数值+文本特征兜底")
            is_fallback = True
            with torch.no_grad():
                # 用零图像做占位
                dummy_img = torch.zeros(1, 1, 400, 400, device=self.device)
                _, _, _, _, output = self.model(
                    dummy_img, dummy_img, dummy_img, numerical, lang_embedding
                )
                prob = torch.softmax(output, dim=1)[0, 1].item()
                probs.append(prob)
                eye_names.append("fallback")

        # 双眼取平均
        avg_prob = sum(probs) / len(probs)
        cad_result = 1 if avg_prob >= 0.5 else 0

        if avg_prob < 0.35:
            risk_level = 1
        elif avg_prob < 0.65:
            risk_level = 2
        else:
            risk_level = 3

        confidence = round(min(avg_prob, 1 - avg_prob) + 0.35, 4)
        confidence = min(confidence, 0.99)
        # 兜底模式下置信度打折，避免误导
        if is_fallback:
            confidence = round(confidence * 0.6, 4)

        return {
            "cad_probability": round(avg_prob, 4),
            "cad_result": cad_result,
            "risk_level": risk_level,
            "confidence": round(confidence, 4),
            "detail": {
                "modality": "chdnet-multimodal",
                "eye_probs": {name: round(p, 4) for name, p in zip(eye_names, probs)},
                "has_retinal": any(
                    v for eye in retinal_images.values()
                    if isinstance(eye, dict)
                    for v in eye.values() if v
                ),
                "is_fallback": is_fallback,
                "fallback_reason": "missing_retinal_images" if is_fallback else None,
                "warning": "仅基于临床指标的初筛结果，建议补充眼底图像以获得完整多模态评估" if is_fallback else None,
            },
        }

    def _encode_text(self, text: str) -> torch.Tensor:
        """用BiomedBERT编码临床文本，返回(1, 2304)的tensor。"""
        encoding = self.tokenizer(
            text,
            add_special_tokens=True,
            max_length=self.max_length,
            truncation=True,
            padding="max_length",
            return_token_type_ids=False,
            return_attention_mask=True,
            return_tensors="pt",
        )
        input_ids = encoding["input_ids"].to(self.device)
        attention_mask = encoding["attention_mask"].to(self.device)

        with torch.no_grad():
            output = self.bert_model(input_ids, attention_mask=attention_mask)
            last_hidden = output.last_hidden_state  # (1, seq_len, 768)
            cls_emb = last_hidden[:, 0, :]           # (1, 768)
            mean_emb = last_hidden.mean(dim=1)        # (1, 768)
            max_emb, _ = last_hidden.max(dim=1)       # (1, 768)
            combined = torch.cat([cls_emb, mean_emb, max_emb], dim=1)  # (1, 2304)

        return combined


def _make_opt():
    """构建CHDNet所需的opt参数对象。"""
    import argparse
    opt = argparse.Namespace(
        in_channels=1,
        info_dim=103,
        num_classes=2,
        feature_dim=256,
        pre_train=False,
        pre_model_path="",
    )
    return opt


# ── 全局单例 ────────────────────────────────────────────────────────
_service: Optional[CHDInferenceService] = None


def get_service() -> CHDInferenceService:
    global _service
    if _service is None:
        raise RuntimeError("CHDInferenceService 未初始化，请先调用 init_service()")
    return _service


def init_service(
    model_path: str | None = None,
    bert_path: str | None = None,
    device: str = "auto",
):
    global _service
    model_path = model_path or os.environ.get(
        "CHD_MODEL_PATH", os.path.join(os.path.dirname(__file__), "..", "models", "best_model.pth")
    )
    bert_path = bert_path or os.environ.get(
        "CHD_BERT_PATH",
        os.path.join(
            os.path.dirname(__file__), "..", "premodels",
            "microsoft", "BiomedNLP-BiomedBERT-base-uncased-abstract-fulltext",
        ),
    )
    _service = CHDInferenceService(model_path=model_path, bert_path=bert_path, device=device)
    logger.info("CHDInferenceService 初始化完成")
