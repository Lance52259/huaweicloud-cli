# StopSyncTask

This API is used to pause a synchronization task that is being synchronized. Currently, this API is only CN North-Beijing4, CN East-Shanghai1 and Southwest-Guiyang1.

- Service: OMS (OMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/sync-tasks/{{sync_task_id}}/stop`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sync_task_id
    required    string    path    The synchronization task ID.
```

## Examples

```bash
hcloud OMS StopSyncTask --cli-profile=profileName --project_id=value --sync_task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
