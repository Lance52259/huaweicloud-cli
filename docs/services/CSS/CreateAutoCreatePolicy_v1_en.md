# CreateAutoCreatePolicy

This API is used to configure automatic snapshot creation. By default, a snapshot is created every day.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshot/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster for which you want to create snapshots automatically.
  --enable
    required    string    body    Whether to enable the automatic snapshot creation policy.
    - **true**: The automatic snapshot creation policy is enabled.
    - **false**:The automatic snapshot creation policy is disabled, and other parameters do not need to be delivered.
  --delete_auto
    optional    string    body    Whether to clear all the automatically created snapshots when the automatic snapshot creation policy is disabled. The default value is **false**, indicating that automatically created snapshots will not be deleted. If this parameter is set to **true**, all created snapshots will be deleted when the automatic snapshot creation policy is disabled.
  --frequency
    optional    string    body    The execution frequency of automatically creating snapshots.
  --indices
    optional    string    body    Name of the index to be backed up. * indicates all indexes.
  --keepday
    optional    integer    body    Snapshot retention period. The value ranges from 1 to 90. Expired snapshots will be automatically deleted on the half hour.
  --period
    optional    string    body    Time when a snapshot is created every day. Snapshots can only be created on the hour. The time format is the time followed by the time zone, specifically, **HH:mm z**. In the format, **HH:mm** refers to the hour time and **z** refers to the time zone. For example, **00:00 GMT+08:00** and **01:00 GMT+08:00**.
  --prefix
    optional    string    body    Prefix of a snapshot that is automatically created, which is manually entered. Enter up to 32 characters and start with a lowercase letter. Lowercase letters, digits, hyphens (-), and underscores (_) are allowed.
```

## Examples

1. Run `hcloud CSS CreateAutoCreatePolicy/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateAutoCreatePolicy/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "delete_auto": "value",
    "enable": "value",
    "frequency": "value",
    "indices": "value",
    "keepday": 1,
    "period": "value",
    "prefix": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS CreateAutoCreatePolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
