#!/usr/bin/env python3
"""Generate a printable QR for the SmartLibrary desk route.
Usage: python tools/generate_qr.py http://172.20.10.3:5173/masa/1
Dependency: python -m pip install qrcode[pil]
"""
import sys
from pathlib import Path
from urllib.parse import urlparse

def main() -> None:
    if len(sys.argv) not in (2, 3):
        raise SystemExit("Usage: python tools/generate_qr.py <http(s)://host:port/masa/1> [output.png]")
    url = sys.argv[1]
    parsed = urlparse(url)
    if parsed.scheme not in ("http", "https") or not parsed.netloc or not parsed.path.startswith("/masa/"):
        raise SystemExit("Use a complete http(s) SmartLibrary /masa/<id> URL.")
    try:
        import qrcode
    except ImportError as exc:
        raise SystemExit("First install: python -m pip install qrcode[pil]") from exc
    output = Path(sys.argv[2]) if len(sys.argv) == 3 else Path("SmartLibrary_A1_QR.png")
    qr = qrcode.QRCode(error_correction=qrcode.constants.ERROR_CORRECT_M, border=4, box_size=12)
    qr.add_data(url)
    qr.make(fit=True)
    qr.make_image(fill_color="black", back_color="white").save(output)
    print(f"QR: {output.resolve()} -> {url}")
    print("Print and test with a separate phone on the same reachable LAN.")

if __name__ == "__main__":
    main()
