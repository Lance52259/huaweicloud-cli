# StartAutoCreateSnapshots

This API is used to enable the automatic snapshot creation function.

- Service: CSS (CSS)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/clusters/{{cluster_id}}/snapshots/policy/open`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster that the snapshot belongs to.
  --keepday
    required    integer    body    Number of days that a snapshot is retained. The value range is 1 to 90. Expired snapshots will be automatically deleted on the half hour.
  --prefix
    required    string    body    Prefix of a snapshot that is automatically created, which is manually entered. Enter up to 32 characters and start with a lowercase letter. Lowercase letters, digits, hyphens (-), and underscores (_) are allowed.
  --frequency
    optional    string    body    The execution frequency of automatically creating snapshots.
  --indices
    optional    string    body    Name of an index to be restored. Multiple indexes are separated by commas (,). By default, all indexes are restored. You can use \ * to match multiple indexes. For example, if you specify 2018-06\*, then the data of the indexes with the prefix **2018-06** will be restored.The value can contain 0 to 1,024 characters. Uppercase letters, spaces, and the following special characters are not allowed: \"\\<|>/?The default value is \*, indicating that all indexes are restored.
  --period
    optional    string    body    Time when a snapshot is created every day. Snapshots can only be created on the hour. The time format is the time followed by the time zone, specifically, **HH:mm z**. In the format, **HH:mm** refers to the hour time and **z** refers to the time zone. For example, **00:00 GMT+08:00** and **01:00 GMT+08:00**.
```

## Examples

1. Run `hcloud CSS StartAutoCreateSnapshots/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS StartAutoCreateSnapshots/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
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
hcloud CSS StartAutoCreateSnapshots/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
