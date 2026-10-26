# StopTaskGroup

This API is used to pause a migration task group by ID when the migration task group is in creating or monitoring state.

- Service: OMS (OMS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/taskgroups/{{group_id}}/stop`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    The task group ID.
```

## Examples

```bash
hcloud OMS StopTaskGroup --cli-profile=profileName --project_id=value --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
