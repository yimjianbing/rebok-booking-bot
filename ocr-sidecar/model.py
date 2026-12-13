import sys
import os
import numpy as np
from pathlib import Path

SIDECAR_DIR = Path(__file__).resolve().parent
REPO = SIDECAR_DIR / "vendor/OpenOCR"
CKPT = SIDECAR_DIR / "ckpt/svtrv2_b_en/best.pth"
CFG = REPO / "configs/rec/svtrv2/svtrv2_smtr_gtc_rctc_infer.yml"
sys.path.insert(0, str(REPO))

def load_model(device: str, ckpt: Path):
    
   
    if not ckpt.exists():
        sys.exit(f'checkpoint missing: {ckpt}\nrun ./setup.sh first')
        
    os.chdir(REPO)
        
    from tools.engine.config import Config
    from tools.infer_rec import OpenRecognizer
    

    cfg = Config(str(CFG)).cfg
    cfg['Global']['pretrained_model'] = str(ckpt)
    cfg['Global']['device'] = device
    
    return OpenRecognizer(config=cfg, use_gpu='false' if device == 'cpu' else 'true')
    
def tight_crop(img, padding: int = 6, threshold: int = 128):
      
    gray = np.array(img.convert('L'))  # grayscale the image
    ink = gray < threshold # create a 2d boolean array where True means the pixel is "ink" (darker than the threshold)
    if not ink.any():
        return img  # means no dark spots was found
    rows = np.where(ink.any(axis=1))[0]
    cols = np.where(ink.any(axis=0))[0]
    y0, y1 = int(rows[0]), int(rows[-1])
    x0, x1 = int(cols[0]), int(cols[-1])
    height, width = gray.shape #
    
    return img.crop((max(0, x0 - padding), max(0, y0 - padding), min(width, x1 + 1 + padding), min(height, y1 + 1 + padding)))