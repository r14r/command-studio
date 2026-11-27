---
title: "REST API"
permalink: /api/
---

## Endpoints

| Method | Path | Purpose |
|---|---|---|
| GET | /api/commands | Command list |
| GET | /api/command?id=… | Details |
| GET | /api/workflows | Workflow list |
| POST | /api/parameters | Resolve dropdowns |
| POST | /api/run | Start run |
| GET | /api/run?id=… | Status and logs |
| GET | /api/runs | History |
| POST | /api/cancel | Cancel |
| GET | /api/files?path=… | Directory |
| GET | /api/file?path=… | Text and revision |
| POST | /api/file | Save existing file |

## Start a demo
Run the universal example before trying:
```bash
curl -s http://127.0.0.1:8080/api/workflows
curl -s -X POST http://127.0.0.1:8080/api/run \
  -H 'Content-Type: application/json' \
  -H 'X-Studio-Request: 1' \
  -d '{"id":"complete-book","workflow":true,"confirmed":true,"values":{"book":"26","engine":"local","model":"sdxl"}}'
```
The API returns a run ID; poll /api/run?id=ID. POST requests require the Studio header. The confirmation boolean remains part of the API contract, although Run no longer displays a dialog.
{% include capture.html file="/assets/terminal/api.gif" alt="API workflow execution" %}

## Live execution stream

`GET /api/events?id=RUN_ID` returns `text/event-stream`. Each `run` event contains the latest run snapshot, including status, steps and cumulative bounded output. The stream closes on terminal status. Clients can reconnect and receive a fresh snapshot; the existing status endpoint remains available for recovery.
