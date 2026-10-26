# BatchDeleteModel

Delete models in batches (partial failure is supported).

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/model-providers/{{provider_id}}/models/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --provider_id
    required    string    path    Provider ID.
  --model_ids.[N]
    required    array<string>    body    Model ID list.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchDeleteModel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchDeleteModel --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "model_ids": [
      {}
    ]
  },
  "path": {
    "provider_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchDeleteModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  deleted_count
    integer    Number of deleted items.
  failed_count
    integer    Number of failed items.
  failed_details.[N].model_id
    string    Model ID.
  failed_details.[N].reason
    string    Failure cause.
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
