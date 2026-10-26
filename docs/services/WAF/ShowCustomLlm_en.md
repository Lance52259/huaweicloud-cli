# ShowCustomLlm

Query Custom LLM Details

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/aiguard/custom-llms/{{llmId}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --llmId
    required    string    path    **Parameter Description:**
    Custom LLM ID
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
```

## Examples

```bash
hcloud WAF ShowCustomLlm --cli-profile=profileName --project_id=value --llmId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Custom LLM ID
  name
    string    Custom LLM name
  description
    string    Custom LLM description
  model_name
    string    Model name
  protocol
    string    Protocol type
  url
    string    API address
  referenced_policies.[N].policy_id
    string    Policy ID
  referenced_policies.[N].policy_name
    string    Policy name
  create_time
    integer    Creation time
  update_time
    integer    Update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 0,
  "description": "string",
  "id": "string",
  "model_name": "string",
  "name": "string",
  "protocol": "string",
  "referenced_policies": [
    {
      "policy_id": "string",
      "policy_name": "string"
    }
  ],
  "update_time": 0,
  "url": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
