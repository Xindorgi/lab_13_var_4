import asyncio
import json
import os

from dotenv import load_dotenv
from nats.aio.client import Client as NATS
from groq import Groq

# OpenTelemetry
from opentelemetry import trace
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.resources import Resource
from opentelemetry.semconv.resource import ResourceAttributes
from opentelemetry.exporter.otlp.proto.grpc.trace_exporter import OTLPSpanExporter
from opentelemetry.sdk.trace.export import BatchSpanProcessor
from opentelemetry import propagate

load_dotenv()

NATS_URL = os.getenv("NATS_URL", "nats://localhost:4222")
GROQ_API_KEY = os.getenv("GROQ_API_KEY")
LLM_MODEL = os.getenv("LLM_MODEL", "llama-3.1-8b-instant")
OTEL_ENDPOINT = os.getenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4317")
SERVICE_NAME = "llm-agent"

resource = Resource(attributes={ResourceAttributes.SERVICE_NAME: SERVICE_NAME})
provider = TracerProvider(resource=resource)
exporter = OTLPSpanExporter(endpoint=OTEL_ENDPOINT, insecure=True)
provider.add_span_processor(BatchSpanProcessor(exporter))
trace.set_tracer_provider(provider)
tracer = trace.get_tracer(__name__)

async def main():
    nc = NATS()
    await nc.connect(NATS_URL)

    groq_client = Groq(api_key=GROQ_API_KEY)

    async def handle(msg):
        ctx = propagate.extract(dict(msg.headers) if msg.headers else {})
        with tracer.start_as_current_span("handle_llm_task", context=ctx) as span:
            data = json.loads(msg.data)
            task_id = data.get("id", "unknown")
            user_id = data.get("user_id", "unknown")
            similar_users = data.get("similar_users", [])

            span.set_attribute("task.id", task_id)
            span.set_attribute("user.id", user_id)

            prompt = f"Сгенерируй персонализированную рекомендацию для пользователя {user_id}, основываясь на похожих пользователях: {', '.join(similar_users)}. Опиши рекомендуемые товары и объясни почему."

            try:
                completion = groq_client.chat.completions.create(
                    model=LLM_MODEL,
                    messages=[{"role": "user", "content": prompt}],
                    temperature=0.7,
                    max_tokens=200,
                )
                llm_output = completion.choices[0].message.content
                span.set_attribute("llm.output", llm_output[:100])
            except Exception as e:
                llm_output = f"LLM error: {str(e)}"
                span.set_status(trace.StatusCode.ERROR, str(e))

            result = {
                "task_id": task_id,
                "llm_output": llm_output,
            }
            headers = {}
            propagate.inject(headers)
            payload = json.dumps(result, ensure_ascii=False).encode('utf-8')
            await nc.publish("tasks.llm.result", payload, headers=headers)

    await nc.subscribe("tasks.llm.process", cb=handle)
    print(f"LLM agent started, listening on tasks.llm.process (model={LLM_MODEL})")
    await asyncio.Future()

if __name__ == '__main__':
    asyncio.run(main())