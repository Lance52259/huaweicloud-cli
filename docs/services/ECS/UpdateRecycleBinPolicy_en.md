# UpdateRecycleBinPolicy

Update recycle bin policy

- Service: ECS (ECS)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/recycle-bin/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy.recycle_threshold_day
    required    integer    body    Specifies the duration for which created VMs can be added to the recycle bin
  --policy.retention_hour
    required    integer    body    Specifies the duration for which created VMs can be added to the recycle bin
```

## Examples

```bash
hcloud ECS UpdateRecycleBinPolicy --cli-profile=profileName --project_id=value --policy.recycle_threshold_day=1 --policy.retention_hour=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
