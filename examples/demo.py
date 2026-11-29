"""Offline parameter demo; all arguments are treated as plain data."""
import json
import sys
import time

mode, *args = sys.argv[1:]
if mode == "models":
    choices = {"local": ["sdxl", "flux"], "remote": ["remote-model", "remote-fast"]}
    print(json.dumps(choices.get(args[0], [])))
elif mode == "configure":
    print(json.dumps(dict(zip(("engine", "model", "format", "verbose"), args)), indent=2))
elif mode == "path":
    print(f"Selected path: {args[0]}")
elif mode == "stage":
    stage, book = args
    total = 6 if stage == "images" else 3
    for current in range(1, total + 1):
        time.sleep(0.5)
        print(json.dumps({"type": "progress", "current": current, "total": total,
                          "message": f"{stage}: book {book}"}), flush=True)
    print(f"\033[32;1m[OK] {stage} completed for book {book}\033[0m", flush=True)
else:
    raise SystemExit("Unknown demo mode")
