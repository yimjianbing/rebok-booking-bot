import io
import json
import os
import tempfile
from pathlib import Path
from http.server import BaseHTTPRequestHandler, HTTPServer
from PIL import Image 
from model import load_model, tight_crop, CKPT

WORKDIR = Path(tempfile.mkdtemp())
PORT = int(os.getenv("OCR_SIDECAR_PORT", "8760"))
MODEL = load_model("cpu", CKPT)
CAPTCHA_SIZE = (161, 75)  # REBOKS captcha width, height in pixels

def read(img_bytes: bytes) -> tuple[str, float]:

   
    img = Image.open(io.BytesIO(img_bytes)).convert("RGB")
    cropped = tight_crop(img)
    
    img_path = WORKDIR / "in.png"
    cropped.save(img_path)
    
    res = MODEL(img_path=str(img_path))[0]
    
    return res["text"], float(res["score"])

def warm_up() -> None:
    buffer = io.BytesIO()
    Image.new("RGB", CAPTCHA_SIZE, "white").save(buffer, format="PNG")
    read(buffer.getvalue())

class Handler(BaseHTTPRequestHandler):
    
    def reply(self, code: int, obj: dict) -> None:
        body = json.dumps(obj).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(body)
        
    def do_GET(self) -> None:
        if self.path == "/health":
            self.reply(200, {"ready": True})
            return
        
        self.reply(404, {"error": "not found"})
        
    def do_POST(self) -> None:
        
        if self.path != "/recognize":
            self.reply(404, {"error": "not found"})
            return
        

        n = int(self.headers.get("Content-Length", 0))
        img = self.rfile.read(n)
        
        if not img:
            self.reply(400, {"error": "empty body"})
            return
        
        text, score = "", 0.0
        try:
            text, score = read(img)
        except Exception as e:
            self.reply(422, {"error": str(e)})
            return
            
        self.reply(200, {"text": text, "score": score})
        return

def main():
    
    warm_up()
    server = HTTPServer(("0.0.0.0", PORT), Handler)
    print(f"ocr-sidecar: ready on 0.0.0.0:{PORT}", flush=True)
    server.serve_forever()
    
    
    
if __name__ == "__main__":
    main()