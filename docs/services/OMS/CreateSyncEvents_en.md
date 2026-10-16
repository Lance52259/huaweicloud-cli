# CreateSyncEvents

This API is used to create a synchronization event when objects in the source bucket need to be synchronized. Then the system synchronizes the objects contained in the synchronization event.(Available in regions cn-north-4, cn-north-1 only.)

- Service: OMS (OMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/sync-tasks/{{sync_task_id}}/events`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sync_task_id
    required    string    path    The synchronization task ID.
  --object_keys.[N]
    required    array<string>    body    The URL-encoded names of objects to be synchronized.
```

## Examples

1. Run `hcloud OMS CreateSyncEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS CreateSyncEvents --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "object_keys": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "sync_task_id": "value"
  }
}
```

```bash
hcloud OMS CreateSyncEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
