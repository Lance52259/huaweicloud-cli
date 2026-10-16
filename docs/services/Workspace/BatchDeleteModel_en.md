# BatchDeleteModel

Delete models in batches (partial failure is supported).

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/model-providers/{{provider_id}}/models/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --provider_id
    required    string    path    Provider ID.
  --model_ids.[N]
    required    array<string>    body    Model ID list.
```

## Examples

1. Run `hcloud Workspace BatchDeleteModel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchDeleteModel --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud Workspace BatchDeleteModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
