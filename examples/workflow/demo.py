"""Deterministic demo, no external services or generated files."""
import json
import sys
import time

stage, book = sys.argv[1:3]
total = 6 if stage == "images" else 3
for current in range(1, total + 1):
    time.sleep(0.6)
    print(json.dumps({"type": "progress", "current": current, "total": total,
                      "message": f"{stage}: book {book}"}), flush=True)
print(f"\033[32;1m[OK] {stage} completed for book {book}\033[0m", flush=True)
