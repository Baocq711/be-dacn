import os
import time
import uuid
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from gradio_client import Client, handle_file
import uvicorn
from dotenv import load_dotenv
import cloudinary
import cloudinary.uploader

# Tải các biến môi trường từ file .env nếu có
load_dotenv()

# Lấy cấu hình từ biến môi trường (kèm giá trị fallback mặc định)
GRADIO_CLIENT_URL = os.getenv("GRADIO_CLIENT_URL", "http://host.docker.internal:7860/")
APP_HOST = os.getenv("APP_HOST", "0.0.0.0")
APP_PORT = int(os.getenv("APP_PORT", 8000))
APP_RELOAD = os.getenv("APP_RELOAD", "True").lower() in ("true", "1", "t")

CLOUDINARY_CLOUD_NAME = os.getenv("CLOUDINARY_CLOUD_NAME")
CLOUDINARY_API_KEY = os.getenv("CLOUDINARY_API_KEY")
CLOUDINARY_API_SECRET = os.getenv("CLOUDINARY_API_SECRET")
CLOUDINARY_RESULT_FOLDER = os.getenv("CLOUDINARY_RESULT_FOLDER", "vton-results")
CLOUDINARY_MASK_FOLDER = os.getenv("CLOUDINARY_MASK_FOLDER", "vton-masks")

if not (CLOUDINARY_CLOUD_NAME and CLOUDINARY_API_KEY and CLOUDINARY_API_SECRET):
    raise RuntimeError(
        "Cloudinary config missing: require CLOUDINARY_CLOUD_NAME, CLOUDINARY_API_KEY, CLOUDINARY_API_SECRET"
    )

cloudinary.config(
    cloud_name=CLOUDINARY_CLOUD_NAME,
    api_key=CLOUDINARY_API_KEY,
    api_secret=CLOUDINARY_API_SECRET,
    secure=True,
)

# Khởi tạo FastAPI app
app = FastAPI(title="Virtual Try-On API")

# Khởi tạo Gradio Client trỏ tới model đang chạy
tryon_client = Client(GRADIO_CLIENT_URL)

# Định nghĩa cấu trúc dữ liệu JSON đầu vào (Payload)
class TryonRequest(BaseModel):
    human_img_url: str  # URL hoặc đường dẫn local của ảnh người
    garment_img_url: str # URL hoặc đường dẫn local của ảnh quần áo
    garment_des: str = "A detailed description"
    is_checked: bool = True
    is_checked_crop: bool = False
    denoise_steps: int = 30
    seed: int = 42


def _upload_to_cloudinary(file_ref, folder: str) -> str:
    # Cloudinary SDK chấp nhận cả local path lẫn remote URL trong cùng một call
    resp = cloudinary.uploader.upload(
        file_ref,
        folder=folder,
        public_id=uuid.uuid4().hex,
        resource_type="image",
    )
    return resp["secure_url"]


@app.post("/api/tryon")
async def process_tryon(req: TryonRequest):
    started_at = time.time()
    try:
        # Gọi tới Gradio Model
        result = tryon_client.predict(
            dict={
                "background": handle_file(req.human_img_url),
                "layers": [],
                "composite": None
            },
            garm_img=handle_file(req.garment_img_url),
            garment_des=req.garment_des,
            is_checked=req.is_checked,
            is_checked_crop=req.is_checked_crop,
            denoise_steps=req.denoise_steps,
            seed=req.seed,
            api_name="/tryon"
        )
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"gradio predict failed: {e}")

    # Result trả về là một tuple với 2 phần tử theo documents của Gradio
    # [0]: Output Image (local path hoặc URL)
    # [1]: Masked image output (local path hoặc URL)
    try:
        output_url = _upload_to_cloudinary(result[0], CLOUDINARY_RESULT_FOLDER)
        masked_url = _upload_to_cloudinary(result[1], CLOUDINARY_MASK_FOLDER)
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"cloudinary upload failed: {e}")

    return {
        "status": "success",
        "data": {
            "output_image_url": output_url,
            "masked_image_url": masked_url,
            "processing_time": round(time.time() - started_at, 3),
        }
    }

if __name__ == "__main__":
    # Chạy server với các cấu hình từ env
    uvicorn.run("main:app", host=APP_HOST, port=APP_PORT, reload=APP_RELOAD)
