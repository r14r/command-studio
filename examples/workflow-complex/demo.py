"""Safe workflow demonstration: no files are published or network calls made."""
import json
import sys
import time

task, book = sys.argv[1:3]
for step in range(1, 4):
    time.sleep(0.5)
    print(json.dumps({"type": "progress", "current": step, "total": 3,
                      "message": f"{task}: book {book}"}), flush=True)
print(f"[OK] {task}: book {book}", flush=True)
