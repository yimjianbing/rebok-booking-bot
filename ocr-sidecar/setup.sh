#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

if [ ! -f .venv/bin/python ]; then
    python3 -m venv .venv
fi

.venv/bin/pip install -r requirements.txt

if [ ! -d vendor/OpenOCR/.git ]; then
    git clone https://github.com/Topdu/OpenOCR.git vendor/OpenOCR
fi

git -C vendor/OpenOCR checkout 0d522801ec6dc1df852c6b6d4ed6a08f5127ed97

if [ ! -f ckpt/svtrv2_b_en/best.pth ]; then
    .venv/bin/gdown --folder https://drive.google.com/drive/folders/11u11ptDzQ4BF9RRsOYdZnXl6ell2h4jN -O ckpt/svtrv2_b_en
fi