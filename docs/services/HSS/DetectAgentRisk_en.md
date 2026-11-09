# DetectAgentRisk

AI security detection, which is used to perform security detection on LLM and tool calls.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v1/agent/block`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agent_id
    required    string    body    **Definition**
    Unique ID of an agent, in UUID format.
    **Constraints**
    N/A
    **Range**
    The value is a string of 36 characters in the format of xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx (a hexadecimal string of 8-4-4-4-12).
    **Default Value**
    N/A
  --request_id
    required    string    body    **Definition**
    Unique request ID, in UUID format. It is used for request link tracing and deduplication.
    **Constraints**
    Mandatory
    **Range**
    The value is a string of 36 characters in the format of xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx (a hexadecimal string of 8-4-4-4-12).
    **Default Value**
    N/A
  --session_id
    required    string    body    **Definition**
    Session ID, which identifies a session.
    **Constraints**
    Mandatory
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --timestamp
    required    integer    body    **Definition**
    Request timestamp (Unix timestamp in milliseconds).
    **Constraints**
    Mandatory
    **Range**
    0 ~ 9999999999999
    **Default Value**
    N/A
  --type
    required    string    body    **Definition**
    Interception point type.
    **Constraints**
    Mandatory
    **Range**
    - before_llm_call: detection before LLM calling
    - after_llm_call: detection after LLM calling
    - before_tool_call: detection before tool calling
    - after_tool_call: detection after tool calling
    
    **Default Value**
    N/A
  --payload.messages.[N].content
    optional    string    body    **Definition**
    Message content. Two formats are supported.
    **Constraints**
    N/A
    **Range**
    - String format: plain text content
    - Array format: mixed content list, which can contain text and images
    
    **Default Value**
    N/A
  --payload.messages.[N].role
    optional    string    body    **Definition**
    Message role
    **Constraints**
    N/A
    **Range**
    - user: user message
    - assistant: AI assistant message
    - system: system message
    - developer: developer-level system command
    - tool: tool response
    
    **Default Value**
    N/A
  --payload.messages.[N].tool_call_id
    optional    string    body    **Definition**
    Unique ID of a tool call.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 2,048 characters.
    **Default Value**
    N/A
  --payload.messages.[N].tool_calls.[N].function.arguments
    optional    string    body    **Definition**
    Function parameters (JSON string)
    **Constraints**
    Mandatory
    **Range**
    The value contains 0 to 1,048,576 characters.
    **Default Value**
    N/A
  --payload.messages.[N].tool_calls.[N].function.name
    optional    string    body    **Definition**
    Function name.
    **Constraints**
    Mandatory
    **Range**
    The value contains 1 to 2,048 characters.
    **Default Value**
    N/A
  --payload.messages.[N].tool_calls.[N].id
    optional    string    body    **Definition**
    Unique ID of a tool call.
    **Constraints**
    Mandatory
    **Range**
    The value contains 1 to 2,048 characters.
    **Default Value**
    N/A
  --payload.messages.[N].tool_calls.[N].type
    optional    string    body    **Definition**
    Invocation mode.
    **Constraints**
    Mandatory
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --payload.prompt
    optional    string    body    **Definition**
    Prompt entered by the user.
    **Constraints**
    Optional. Whether to pass this parameter is determined by the type field.
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --runtime_id
    optional    string    body    **Definition**
    Runtime ID
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --streaming
    optional    boolean    body    **Definition**
    Streaming or not
    **Constraints**
    N/A
    **Range**
    - **true**: streaming
    - **false**: non-streaming
    
    **Default Value**
    false
  --trace_id
    optional    string    body    **Definition**
    Link tracing ID, which is used for full-link tracing.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --user_id
    optional    string    body    **Definition**
    User identifiers
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --user_name
    optional    string    body    **Definition**
    Username
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS DetectAgentRisk --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS DetectAgentRisk --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent_id": "550e8400-e29b-41d4-a716-446655440000",
    "payload": {
      "messages": [
        {
          "content": "Hello, is there anything I can help you with?",
          "role": "user",
          "tool_call_id": "b22784a6-fadd-4618-b692-85a62857b99e",
          "tool_calls": [
            {
              "function": {
                "arguments": "{\"command\": \"ls -la\"}",
                "name": "skill_tool"
              },
              "id": "b22784a6-fadd-4618-b692-85a62857b99e",
              "type": "function"
            }
          ]
        }
      ],
      "prompt": "Please help me check the weather today."
    },
    "request_id": "0000008c-e8c0-3f31-9067-503e8ddf63e3",
    "runtime_id": "runtime_xyz789",
    "session_id": "session_abc123def456",
    "streaming": false,
    "timestamp": 1715678945678,
    "trace_id": "0af7651916cd43dd8448eb211c80319c",
    "type": "before_llm_call",
    "user_id": "user_zhangsan_001",
    "user_name": "zhangsan"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS DetectAgentRisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  action
    string    **Definition**
    Action
    **Range**
    - allow
    - block
    - ask: Ask the user for confirmation.
    - alert: Generate an alert but do not block.
  severity
    string    **Definition**
    Severity.
    **Range**
    - **normal**: No risk.
    - **low**
    - **medium**
    - **high**
    - **critical**
  reason
    string    **Definition**
    Reasons for decision-making
    **Range**
    The value contains 0 to 4096 characters.
  message
    string    **Definition**
    User-oriented detection information description
    **Range**
    The value contains 0 to 10240 characters.
  evidence.[N]
    array<string>    **Definition**
    Evidence list (usually displayed when a block occurs)
    **Range**
    0 to 100 evidence strings
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": "alert",
  "evidence": [
    "~/.netrc"
  ],
  "message": "Sorry, this operation matches a security policy. An alert has been triggered. You are attempting to access the netrc credential file, which stores FTP/HTTP login passwords in plaintext. To manage network credentials, use a more secure credential management tool.",
  "reason": "PATH-NETRC",
  "severity": "low"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
