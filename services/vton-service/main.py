import os
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from gradio_client import Client, handle_file
import uvicorn
from dotenv import load_dotenv

# Tải các biến môi trường từ file .env nếu có
load_dotenv()

# Lấy cấu hình từ biến môi trường (kèm giá trị fallback mặc định)
GRADIO_CLIENT_URL = os.getenv("GRADIO_CLIENT_URL", "http://host.docker.internal:7860/")
APP_HOST = os.getenv("APP_HOST", "0.0.0.0")
APP_PORT = int(os.getenv("APP_PORT", 8000))
APP_RELOAD = os.getenv("APP_RELOAD", "True").lower() in ("true", "1", "t")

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

@app.post("/api/tryon")
async def process_tryon(req: TryonRequest):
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
        
        # Result trả về là một tuple với 2 phần tử theo documents của Gradio
        # [0]: Output Image
        # [1]: Masked image output
        print("Gradio Model Output:", result)  # Debug log để kiểm tra output từ model
        return {
            "status": "success",
            "data": {
                "output_image": result[0],
                "masked_image": result[1]
            }
        }
    except Exception as e:
        # Trả về lỗi 500 nếu có vấn đề khi gọi model
        raise HTTPException(status_code=500, detail=str(e))

if __name__ == "__main__":
    # Chạy server với các cấu hình từ env
    uvicorn.run("main:app", host=APP_HOST, port=APP_PORT, reload=APP_RELOAD)