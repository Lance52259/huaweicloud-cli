# CreateWorkflowServiceAuth

This API is used to authenticate a real-time service for the billing workflow.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/workflows/service/auth`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --consume.period
    optional    string    body    Billing cycle of a paid workflow.
  --consume.value
    optional    integer    body    Time that can be used by a paid workflow.
  --content_id
    optional    string    body    Gallery asset ID.
  --main_service_id
    optional    string    body    Real-time service ID.
```

## Examples

1. Run `hcloud ModelArts CreateWorkflowServiceAuth --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateWorkflowServiceAuth --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "consume": {
      "period": "value",
      "value": 1
    },
    "content_id": "value",
    "main_service_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts CreateWorkflowServiceAuth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  result
    string    Authentication result.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "result": "available"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
