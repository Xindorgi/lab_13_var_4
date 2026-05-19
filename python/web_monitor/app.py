from fastapi import FastAPI, Request, Form
from fastapi.responses import HTMLResponse, RedirectResponse
from fastapi.templating import Jinja2Templates
import redis
import httpx
import os
import json

app = FastAPI()
templates = Jinja2Templates(directory="templates")

REDIS_HOST = os.getenv("REDIS_HOST", "redis")
REDIS_PORT = int(os.getenv("REDIS_PORT", 6379))
ORCHESTRATOR_URL = os.getenv("ORCHESTRATOR_URL", "http://orchestrator:8080")
NATS_MONITOR_URL = os.getenv("NATS_MONITOR_URL", "http://nats:8222")

r = redis.Redis(host=REDIS_HOST, port=REDIS_PORT, decode_responses=True)

@app.get("/", response_class=HTMLResponse)
async def dashboard(request: Request):
    tasks_evaluated = r.get("tasks_evaluated") or "0"
    last_task_id = r.get("last_task_id") or "N/A"
    last_llm_output = r.get("last_llm_output") or ""

    try:
        async with httpx.AsyncClient() as client:
            resp = await client.get(f"{NATS_MONITOR_URL}/jsz", timeout=2.0)
            nats_data = resp.json()
            nats_data_json = json.dumps(nats_data, indent=2, ensure_ascii=False)
    except Exception:
        nats_data_json = '{"error": "NATS monitor unavailable"}'

    message = request.query_params.get("message", "")

    return templates.TemplateResponse(
        request=request,
        name="index.html",
        context={
            "tasks_evaluated": tasks_evaluated,
            "last_task_id": last_task_id,
            "last_llm_output": last_llm_output,
            "nats_data_json": nats_data_json,
            "message": message,
        }
    )

@app.get("/api/metrics")
async def get_metrics():
    return {
        "tasks_evaluated": r.get("tasks_evaluated") or "0",
        "last_task_id": r.get("last_task_id") or "N/A",
        "last_llm_output": r.get("last_llm_output") or "",
    }

@app.post("/task")
async def create_task(user_id: str = Form(...)):
    async with httpx.AsyncClient() as client:
        resp = await client.post(
            f"{ORCHESTRATOR_URL}/task",
            json={"user_id": user_id}
        )
        if resp.status_code == 202:
            result = resp.json()
            message = f"✅ Задача {result.get('task_id')} успешно создана!"
        else:
            message = f"❌ Ошибка: {resp.text}"
    return RedirectResponse(f"/?message={message}", status_code=303)