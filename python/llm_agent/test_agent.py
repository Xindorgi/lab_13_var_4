import unittest
from unittest.mock import patch, MagicMock, AsyncMock
import json
import asyncio
import sys
import os

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import main

class TestLLMAgent(unittest.TestCase):
    def setUp(self):
        self.loop = asyncio.new_event_loop()
        asyncio.set_event_loop(self.loop)

    def test_handle(self):
        async def run_test():
            main.nc = MagicMock()
            main.nc.publish = AsyncMock()

            mock_completion = MagicMock()
            mock_completion.choices = [MagicMock()]
            mock_completion.choices[0].message.content = "Тестовая рекомендация"
            mock_create = MagicMock(return_value=mock_completion)
            main.groq_client.chat.completions.create = mock_create

            msg = MagicMock()
            task = {"id": "task-123", "user_id": "user1", "similar_users": ["u1", "u2"]}
            msg.data = json.dumps(task, ensure_ascii=False).encode('utf-8')
            msg.headers = {}

            await main.handle(msg)

            main.nc.publish.assert_called_once()
            call_args = main.nc.publish.call_args[0]
            self.assertEqual(call_args[0], "tasks.llm.result")
            published_data = json.loads(call_args[1].decode('utf-8'))
            self.assertIn("llm_output", published_data)
            self.assertEqual(published_data["task_id"], "task-123")

        self.loop.run_until_complete(run_test())

if __name__ == '__main__':
    unittest.main()