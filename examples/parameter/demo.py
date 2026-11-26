"""Offline parameter demo; all arguments are treated as plain data."""
import json
import sys

mode, *args = sys.argv[1:]
if mode == "models":
    choices = {"local": ["sdxl", "flux"], "remote": ["remote-model", "remote-fast"]}
    print(json.dumps(choices.get(args[0], [])))
elif mode == "configure":
    print(json.dumps(dict(zip(("engine", "model", "format", "verbose"), args)), indent=2))
elif mode == "path":
    print(f"Selected path: {args[0]}")
else:
    raise SystemExit("Unknown demo mode")
