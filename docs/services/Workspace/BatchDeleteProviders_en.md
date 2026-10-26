# BatchDeleteProviders

Unbinds providers in batches. If all providers are unbound, status code 200 is returned. If some providers are unbound, status code 207 is returned.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/model-groups/{{group_id}}/providers/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Model group ID.
  --provider_ids.[N]
    required    array<string>    body    Provider ID list.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchDeleteProviders --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchDeleteProviders --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "provider_ids": [
      {}
    ]
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchDeleteProviders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  deleted_count
    integer    Number of successful items.
  failed_count
    integer    Number of failed items.
  failed_details.[N].provider_id
    string    Provider ID.
  failed_details.[N].error_code
    string    Error code.
  failed_details.[N].error_msg
    string    Error information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "deleted_count": 2,
  "failed_count": 0,
  "failed_details": []
}
```
### Successful response example (HTTP 207)

```json
{
  "deleted_count": 2,
  "failed_count": 0,
  "failed_details": [
    {
      "error_code": "WKS.00312004",
      "error_msg": "Provider group association already exists",
      "provider_id": "provider-uuid-002"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
