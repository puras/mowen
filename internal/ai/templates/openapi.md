# OpenAPI import

Turn an OpenAPI fragment into requests that can be run right away.

For every operation of the fragment, produce a JSON object:

{
  "name": "Create user",
  "method": "POST",
  "url": "https://api.example.com/users",
  "params": [{"key": "dry_run", "value": "true", "enabled": true}],
  "headers": [{"key": "Accept", "value": "application/json", "enabled": true}],
  "body": {"type": "json", "content": "{\n  \"name\": \"Ada\"\n}"},
  "auth": {"type": "none"},
  "assertions": [{"type": "status", "operator": "eq", "value": "201", "enabled": true}]
}

Answer with a JSON array of such objects and nothing else. Fill the server URL
from the fragment, use realistic example values, and give every request one
status assertion.
